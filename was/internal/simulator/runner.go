package simulator

import (
	"context"
	"errors"
	"sync"
	"time"

	"ecommerce.local/base/internal/modules/catalog"
	"ecommerce.local/base/internal/modules/users"
	"github.com/google/uuid"
)

type Options struct {
	Mode, Scenario string
	Duration, Pace time.Duration
	MaxOrders      int
}

var smokeScenarios = []string{"browse", "cod_cancel", "cod_delivery", "mock_retry", "negative"}
var continuousScenarios = []string{"browse", "cod_cancel", "browse", "cod_delivery", "browse", "mock_retry", "browse", "negative"}

func (o Options) Validate(f Fixture) error {
	if o.Mode != "smoke" && o.Mode != "continuous" {
		return errors.New("simulator mode must be smoke or continuous")
	}
	found := o.Scenario == "mixed"
	for _, name := range smokeScenarios {
		found = found || name == o.Scenario
	}
	if !found {
		return errors.New("unsupported simulator scenario")
	}
	if o.Pace < 10*time.Millisecond || o.Pace > 10*time.Second || o.Duration < 0 || o.Duration > 24*time.Hour || (o.Duration == 0 && o.Mode != "continuous") || o.MaxOrders < 1 || o.MaxOrders > 10000 {
		return errors.New("pace must be 10ms..10s, duration 0..24h (zero only for continuous), max-orders 1..10000")
	}
	required := 0
	if o.Scenario == "mixed" {
		required = 3
	} else if o.Scenario != "browse" && o.Scenario != "negative" {
		required = 1
	}
	if o.Mode == "smoke" && o.MaxOrders < required*len(f.Buyers) {
		return errors.New("smoke max-orders is too low to cover all selected workflows")
	}
	return nil
}

type Runner struct {
	Fixture Fixture
	Options Options
	Report  *Reporter
	Admin   *Client
	Buyers  []*Client
}

func New(f Fixture, o Options) (*Runner, error) {
	if e := f.Validate(); e != nil {
		return nil, e
	}
	if e := o.Validate(f); e != nil {
		return nil, e
	}
	r := &Runner{Fixture: f, Options: o, Report: NewReporter(uuid.NewString(), f.RunID)}
	gate := &Gate{Pace: o.Pace}
	r.Admin = NewClient(f, f.Admin, gate, r.Report)
	for _, buyer := range f.Buyers {
		r.Buyers = append(r.Buyers, NewClient(f, buyer, gate, r.Report))
	}
	return r, nil
}
func (r *Runner) Preflight(ctx context.Context) error {
	var foundation struct {
		Environment string `json:"environment"`
	}
	foundation, e := fetch[struct {
		Environment string `json:"environment"`
	}](ctx, r.Admin, "target_environment", "GET", "/api/v1/foundation", nil, "", false, 200)
	if e != nil {
		return e
	}
	if foundation.Environment != "test" && foundation.Environment != "development" {
		return errors.New("simulator refuses a non-local-test application environment")
	}
	// Read-only identity probes must all pass before any login or business write.
	for _, owned := range r.Fixture.Products {
		product, e := fetch[catalog.Product](ctx, r.Admin, "target_fixture_identity", "GET", "/api/v1/products/"+owned.ID, nil, "", false, 200)
		if e != nil {
			return e
		}
		if product.ID != owned.ID || product.SKU != owned.SKU {
			return errors.New("target API does not own this simulator fixture")
		}
	}
	return nil
}
func (r *Runner) login(ctx context.Context) error {
	for index, c := range append([]*Client{r.Admin}, r.Buyers...) {
		if e := c.Login(ctx); e != nil {
			return e
		}
		user, e := fetch[users.User](ctx, c, "actor_identity", "GET", "/api/v1/auth/me", nil, "", true, 200)
		if e != nil {
			return e
		}
		role := "Customer"
		if index == 0 {
			role = "Admin"
		}
		if user.ID != c.Account.ID || user.Role != role {
			return &StepError{Stage: "actor_identity", Code: "ACTOR_MISMATCH"}
		}
	}
	return nil
}
func (r *Runner) cycle(ctx context.Context, c *Client, name string) (bool, error) {
	if name != "browse" && name != "negative" && !r.Report.reserve(r.Options.MaxOrders) {
		return true, r.browse(ctx, c)
	}
	switch name {
	case "browse":
		return false, r.browse(ctx, c)
	case "cod_cancel":
		return false, r.cancel(ctx, c)
	case "cod_delivery":
		return false, r.codDelivery(ctx, c)
	case "mock_retry":
		return false, r.mock(ctx, c)
	case "negative":
		return false, r.negative(ctx, c)
	}
	return false, errors.New("unknown scenario")
}
func (r *Runner) Run(parent context.Context, emit func(Summary) error) (Summary, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	if r.Options.Duration > 0 {
		var deadlineCancel context.CancelFunc
		ctx, deadlineCancel = context.WithTimeout(ctx, r.Options.Duration)
		defer deadlineCancel()
	}
	if emit == nil {
		emit = func(Summary) error { return nil }
	}
	if e := emit(r.Report.Snapshot("preflight_and_auth")); e != nil {
		return r.Report.Snapshot("report_failed"), errors.New("cannot write simulator report")
	}
	for _, stage := range []func(context.Context) error{r.Preflight, r.login} {
		if e := stage(ctx); e != nil {
			r.logout()
			s := r.Report.Snapshot("preflight_or_auth_refused")
			_ = emit(s)
			return s, e
		}
	}
	var wg sync.WaitGroup
	for index, c := range r.Buyers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sequence := smokeScenarios
			if r.Options.Mode == "continuous" {
				sequence = continuousScenarios
			}
			if r.Options.Scenario != "mixed" {
				sequence = []string{r.Options.Scenario}
			}
			for iteration := 0; ctx.Err() == nil; iteration++ {
				if r.Options.Mode == "smoke" && iteration >= len(sequence) {
					return
				}
				slot := iteration % len(sequence)
				if r.Options.Mode == "continuous" {
					slot = (iteration + index) % len(sequence)
				}
				name := sequence[slot]
				skipped, e := r.cycle(ctx, c, name)
				if ctx.Err() != nil {
					r.Report.interrupted()
					return
				}
				r.Report.cycle(name, e, skipped)
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	var reportError error
loop:
	for {
		select {
		case <-done:
			break loop
		case <-ticker.C:
			if e := emit(r.Report.Snapshot("running")); e != nil {
				reportError = errors.New("cannot write simulator report")
				cancel()
			}
		}
	}
	reason := "smoke_complete"
	if parent.Err() != nil {
		reason = "interrupted"
	} else if ctx.Err() != nil {
		reason = "duration"
	}
	r.logout()
	summary := r.Report.Snapshot(reason)
	if e := emit(summary); e != nil {
		reportError = errors.New("cannot write simulator report")
	}
	if reportError != nil {
		return summary, reportError
	}
	if summary.Unexpected > 0 {
		return summary, errors.New("simulator found unexpected workflow failures; inspect the report")
	}
	if r.Options.Mode == "smoke" && reason != "smoke_complete" {
		return summary, errors.New("smoke run stopped before all workflows completed")
	}
	return summary, nil
}

// logout revokes only sessions opened by this runner; an empty token means login never succeeded.
func (r *Runner) logout() {
	cleanup, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for _, c := range append([]*Client{r.Admin}, r.Buyers...) {
		if c.Token == "" {
			continue
		}
		c.Gate = &Gate{}
		_, _ = c.Call(cleanup, "POST", "/api/v1/auth/logout", nil, "", false)
	}
}
