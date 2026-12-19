package admin_test

import (
	"net/http"
	"testing"
)

func TestSentenceDetailMissingUUID(t *testing.T) {
	env := setupEnv(t)
	env.login(t)

	const path = "/admin/sentences/550e8400-e29b-41d4-a716-446655440000"
	resp := env.do(t, http.MethodGet, path, nil, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusNotFound)
	}
}
