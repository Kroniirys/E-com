package simulator

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Counts struct {
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Skipped int64 `json:"skipped"`
}
type Failure struct {
	Scenario  string `json:"scenario"`
	Stage     string `json:"stage"`
	Status    int    `json:"status"`
	Code      string `json:"code"`
	RequestID string `json:"request_id,omitempty"`
}
type Summary struct {
	RunID              string            `json:"run_id"`
	FixtureRunID       string            `json:"fixture_run_id"`
	StartedAt          time.Time         `json:"started_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	StopReason         string            `json:"stop_reason"`
	Requests           int64             `json:"requests"`
	Orders             int64             `json:"orders_reserved"`
	InterruptedCycles  int64             `json:"interrupted_cycles"`
	RateLimitWaits     int64             `json:"rate_limit_waits"`
	ExpectedNegatives  int64             `json:"expected_negative_responses"`
	Unexpected         int64             `json:"unexpected_scenario_failures"`
	Statuses           map[string]int64  `json:"http_statuses"`
	Scenarios          map[string]Counts `json:"scenarios"`
	Failures           []Failure         `json:"failure_samples"`
	LatencySampleCount int               `json:"latency_sample_count"`
	LatencyMeanMS      *float64          `json:"latency_mean_ms"`
	LatencyP95MS       *float64          `json:"latency_p95_ms_last_2000"`
}

// Reporter stores bounded samples, never request bodies, cookies or credentials.
type Reporter struct {
	mu        sync.Mutex
	s         Summary
	latencies []float64
	next      int
	sum       float64
}

func NewReporter(runID, fixture string) *Reporter {
	return &Reporter{s: Summary{RunID: runID, FixtureRunID: fixture, StartedAt: time.Now().UTC(), Statuses: map[string]int64{}, Scenarios: map[string]Counts{}, Failures: []Failure{}}}
}
func (r *Reporter) request(status int, d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.s.Requests++
	r.s.Statuses[statusLabel(status)]++
	value := float64(d.Microseconds()) / 1000
	r.sum += value
	if len(r.latencies) < 2000 {
		r.latencies = append(r.latencies, value)
	} else {
		r.latencies[r.next] = value
		r.next = (r.next + 1) % 2000
	}
}
func (r *Reporter) Snapshot(reason string) Summary {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.s
	s.UpdatedAt = time.Now().UTC()
	s.StopReason = reason
	s.Statuses = map[string]int64{}
	for k, v := range r.s.Statuses {
		s.Statuses[k] = v
	}
	s.Scenarios = map[string]Counts{}
	for k, v := range r.s.Scenarios {
		s.Scenarios[k] = v
	}
	s.Failures = append([]Failure{}, r.s.Failures...)
	values := append([]float64{}, r.latencies...)
	sort.Float64s(values)
	s.LatencySampleCount = len(values)
	if len(values) > 0 {
		mean := r.sum / float64(r.s.Requests)
		p95 := values[int(math.Ceil(float64(len(values))*.95))-1]
		s.LatencyMeanMS = &mean
		s.LatencyP95MS = &p95
	}
	return s
}
func (r *Reporter) cycle(name string, err error, skipped bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.s.Scenarios[name]
	if skipped && err == nil {
		c.Skipped++
	} else if err == nil {
		c.Passed++
	} else {
		c.Failed++
		r.s.Unexpected++
		if len(r.s.Failures) < 20 {
			f := Failure{Scenario: name, Stage: "assertion", Code: "INVARIANT_FAILED"}
			if e, ok := err.(*StepError); ok {
				f.Stage = e.Stage
				f.Status = e.Status
				f.Code = e.Code
				f.RequestID = e.RequestID
			}
			r.s.Failures = append(r.s.Failures, f)
		}
	}
	r.s.Scenarios[name] = c
}
func (r *Reporter) reserve(limit int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.s.Orders >= int64(limit) {
		return false
	}
	r.s.Orders++
	return true
}
func (r *Reporter) negative()    { r.mu.Lock(); r.s.ExpectedNegatives++; r.mu.Unlock() }
func (r *Reporter) limited()     { r.mu.Lock(); r.s.RateLimitWaits++; r.mu.Unlock() }
func (r *Reporter) interrupted() { r.mu.Lock(); r.s.InterruptedCycles++; r.mu.Unlock() }
func SaveReport(path string, s Summary) error {
	file, e := os.CreateTemp(filepath.Dir(path), "sim-report-*")
	if e != nil {
		return e
	}
	defer os.Remove(file.Name())
	if e = json.NewEncoder(file).Encode(s); e != nil {
		file.Close()
		return e
	}
	if e = file.Close(); e != nil {
		return e
	}
	return os.Rename(file.Name(), path)
}
