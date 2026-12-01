// Package profiling serves bounded pprof requests on a separate optional listener.
package profiling

import (
	"errors"
	"net"
	"net/http"
	"net/http/pprof"
	"strconv"
	"time"
)

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/debug/pprof/" {
			http.NotFound(w, r)
			return
		}
		pprof.Index(w, r)
	})
	for _, name := range []string{"heap", "allocs", "goroutine", "mutex", "block", "threadcreate"} {
		mux.Handle("GET /debug/pprof/"+name, pprof.Handler(name))
	}
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.Header().Set("Allow", "GET")
			http.Error(w, "GET required", 405)
			return
		}
		max, def := 30, 10
		if r.URL.Path == "/debug/pprof/trace" {
			max, def = 5, 1
		}
		values := r.URL.Query()
		if raw, ok := values["seconds"]; ok {
			n, e := strconv.Atoi(raw[0])
			if len(raw) != 1 || e != nil || n < 1 || n > max {
				http.Error(w, "profile duration is outside its limit", 400)
				return
			}
		} else if r.URL.Path == "/debug/pprof/profile" || r.URL.Path == "/debug/pprof/trace" {
			values.Set("seconds", strconv.Itoa(def))
			r.URL.RawQuery = values.Encode()
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

// Start reports bind failures synchronously. Closing the server cancels the listener immediately.
func Start(enabled bool, address string, onFailure func()) (func(), error) {
	if !enabled {
		return func() {}, nil
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, errors.New("pprof listener is unavailable")
	}
	server := &http.Server{Handler: Handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 16 << 10}
	go func() {
		if e := server.Serve(listener); e != nil && !errors.Is(e, http.ErrServerClosed) {
			onFailure()
		}
	}()
	return func() { _ = server.Close() }, nil
}
