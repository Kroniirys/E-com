package simulator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type StepError struct {
	Stage     string
	Status    int
	Code      string
	RequestID string
}

func (e *StepError) Error() string { return "simulator step failed: " + e.Stage + " (" + e.Code + ")" }
func statusLabel(n int) string {
	if n == 0 {
		return "transport"
	}
	return strconv.Itoa(n)
}

var safeCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

type Gate struct {
	mu   sync.Mutex
	next time.Time
	Pace time.Duration
}

func (g *Gate) wait(ctx context.Context) error {
	g.mu.Lock()
	delay := time.Until(g.next)
	if delay < 0 {
		delay = 0
	}
	g.next = time.Now().Add(delay + g.Pace)
	g.mu.Unlock()
	return pause(ctx, delay)
}
func pause(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type Response struct {
	Status     int
	Data       json.RawMessage
	Code       string
	RequestID  string
	RetryAfter time.Duration
}
type Client struct {
	mu           sync.Mutex
	Base, Origin string
	Account      Account
	Token        string
	HTTP         *http.Client
	Gate         *Gate
	Report       *Reporter
}

func NewClient(f Fixture, a Account, g *Gate, r *Reporter) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{Base: strings.TrimRight(f.BaseURL, "/"), Origin: strings.TrimRight(f.Origin, "/"), Account: a, HTTP: &http.Client{Timeout: 10 * time.Second, Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, Gate: g, Report: r}
}
func (c *Client) raw(ctx context.Context, method, path string, body any, token, key string) (Response, error) {
	var data []byte
	var e error
	if body != nil {
		data, e = json.Marshal(body)
		if e != nil {
			return Response{}, errors.New("invalid simulator request")
		}
	}
	if e = c.Gate.wait(ctx); e != nil {
		return Response{}, e
	}
	req, e := http.NewRequestWithContext(ctx, method, c.Base+path, bytes.NewReader(data))
	if e != nil {
		return Response{}, errors.New("invalid simulator target")
	}
	req.Header.Set("Origin", c.Origin)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	started := time.Now()
	response, e := c.HTTP.Do(req)
	if e != nil {
		c.Report.request(0, time.Since(started))
		return Response{}, &StepError{Stage: "transport", Code: "HTTP_UNAVAILABLE"}
	}
	defer response.Body.Close()
	out := Response{Status: response.StatusCode, RequestID: response.Header.Get("X-Request-ID")}
	if !safeCode.MatchString(out.RequestID) {
		out.RequestID = ""
	}
	if n, e := strconv.Atoi(response.Header.Get("Retry-After")); e == nil && n > 0 && n <= 120 {
		out.RetryAfter = time.Duration(n) * time.Second
	}
	raw, e := io.ReadAll(io.LimitReader(response.Body, (2<<20)+1))
	c.Report.request(out.Status, time.Since(started))
	if e != nil || len(raw) > 2<<20 {
		return out, &StepError{Stage: "response", Code: "INVALID_RESPONSE"}
	}
	if len(raw) > 0 {
		var envelope struct {
			Data  json.RawMessage `json:"data"`
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &envelope) != nil {
			return out, &StepError{Stage: "response", Status: out.Status, Code: "INVALID_JSON"}
		}
		out.Data = envelope.Data
		if safeCode.MatchString(envelope.Error.Code) {
			out.Code = envelope.Error.Code
		}
	}
	return out, nil
}
func (c *Client) retry(ctx context.Context, method, path string, body any, token, key string) (Response, error) {
	for attempt := 0; attempt < 3; attempt++ {
		out, e := c.raw(ctx, method, path, body, token, key)
		if e != nil || out.Status != 429 {
			return out, e
		}
		c.Report.limited()
		delay := out.RetryAfter
		if delay == 0 {
			delay = time.Second
		}
		if e = pause(ctx, delay); e != nil {
			return Response{}, e
		}
	}
	return Response{}, &StepError{Stage: "rate_limit", Status: 429, Code: "RATE_LIMITED"}
}
func (c *Client) Login(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	out, e := c.retry(ctx, "POST", "/api/v1/auth/login", map[string]string{"email": c.Account.Email, "password": c.Account.Password}, "", "")
	if e != nil {
		return e
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if out.Status != 200 || json.Unmarshal(out.Data, &token) != nil || token.AccessToken == "" {
		return &StepError{Stage: "login", Status: out.Status, Code: "LOGIN_FAILED", RequestID: out.RequestID}
	}
	c.Token = token.AccessToken
	return nil
}
func (c *Client) Call(ctx context.Context, method, path string, body any, key string, auth bool) (Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	token := ""
	if auth {
		token = c.Token
	}
	out, e := c.retry(ctx, method, path, body, token, key)
	if e != nil {
		return out, e
	}
	if auth && out.Status == 401 {
		refreshed, e := c.retry(ctx, "POST", "/api/v1/auth/refresh", nil, "", "")
		if e != nil {
			return out, e
		}
		var t struct {
			AccessToken string `json:"access_token"`
		}
		if refreshed.Status != 200 || json.Unmarshal(refreshed.Data, &t) != nil || t.AccessToken == "" {
			return out, &StepError{Stage: "refresh", Status: refreshed.Status, Code: "AUTH_REFRESH_FAILED", RequestID: refreshed.RequestID}
		}
		c.Token = t.AccessToken
		return c.retry(ctx, method, path, body, c.Token, key)
	}
	return out, nil
}
func fetch[T any](ctx context.Context, c *Client, stage, method, path string, body any, key string, auth bool, want int) (T, error) {
	var value T
	out, e := c.Call(ctx, method, path, body, key, auth)
	if e != nil {
		return value, e
	}
	if out.Status != want {
		return value, &StepError{Stage: stage, Status: out.Status, Code: "UNEXPECTED_HTTP_" + statusLabel(out.Status), RequestID: out.RequestID}
	}
	if want >= 400 {
		c.Report.negative()
		return value, nil
	}
	if want == 204 {
		return value, nil
	}
	if json.Unmarshal(out.Data, &value) != nil {
		return value, &StepError{Stage: stage, Status: out.Status, Code: "INVALID_PAYLOAD"}
	}
	return value, nil
}
func send(ctx context.Context, c *Client, stage, method, path string, body any, key string, auth bool, want int) error {
	_, e := fetch[json.RawMessage](ctx, c, stage, method, path, body, key, auth, want)
	return e
}
