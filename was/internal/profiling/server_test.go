package profiling

import (
	"net/http/httptest"
	"testing"
)

func TestProfilingBoundaryAndLimits(t *testing.T) {
	for _, c := range []struct {
		method, path string
		status       int
	}{{"GET", "/debug/pprof/", 200}, {"GET", "/debug/pprof/heap", 200}, {"GET", "/debug/pprof/goroutine?debug=1", 200}, {"POST", "/debug/pprof/heap", 405}, {"GET", "/debug/pprof/cmdline", 404}, {"GET", "/debug/pprof/profile?seconds=999", 400}, {"GET", "/debug/pprof/profile?seconds=0", 400}, {"GET", "/debug/pprof/trace?seconds=6", 400}} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.status {
			t.Fatalf("%s: %d", c.path, w.Code)
		}
	}
	close, e := Start(false, "invalid", func() {})
	if e != nil {
		t.Fatal(e)
	}
	close()
}
