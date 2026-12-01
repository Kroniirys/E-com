package cli

import (
	"net/http"
	"time"
)

func runHealthcheck(get func(string) string) int {
	client := http.Client{Timeout: 2 * time.Second}
	target := get("HEALTHCHECK_URL")
	if target == "" {
		target = "http://127.0.0.1:8080/health/ready"
	}
	response, err := client.Get(target)
	if err != nil {
		return 1
	}
	_ = response.Body.Close()
	if response.StatusCode != 200 {
		return 1
	}
	return 0
}
