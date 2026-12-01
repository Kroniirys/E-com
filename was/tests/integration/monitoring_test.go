//go:build integration

package integration

import "testing"

func TestMonitorRequiresAdminAndRejectsCustomQueries(t *testing.T) {
	f := fixture(t)
	code, body, _ := f.request(t, "GET", "/api/v1/admin/monitor", "", nil, "", nil)
	assertStatus(t, code, 401, body)
	customer := f.login(t, f.Customer.Email).AccessToken
	code, body, _ = f.request(t, "GET", "/api/v1/admin/monitor", customer, nil, "", nil)
	assertStatus(t, code, 403, body)
	admin := f.login(t, f.Admin.Email).AccessToken
	code, body, _ = f.request(t, "GET", "/api/v1/admin/monitor", admin, nil, "", nil)
	assertStatus(t, code, 200, body)
	code, body, _ = f.request(t, "GET", "/api/v1/admin/monitor?query=up", admin, nil, "", nil)
	assertStatus(t, code, 400, body)
	code, body, _ = f.request(t, "GET", "/debug/pprof/heap", admin, nil, "", nil)
	assertStatus(t, code, 404, body)
}
