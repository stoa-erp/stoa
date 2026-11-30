package tenant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeHost(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"ERP.KopiNusantara.ID:443", "erp.kopinusantara.id"},
		{"app.stoa.id.", "app.stoa.id"},
		{"  localhost:8080  ", "localhost"},
		{"127.0.0.1:8080", "127.0.0.1"},
	}

	for _, tc := range valid {
		got, ok := NormalizeHost(tc.in)
		if !ok || got != tc.want {
			t.Errorf("NormalizeHost(%q) = (%q, %v), want (%q, true)", tc.in, got, ok, tc.want)
		}
	}

	invalid := []string{"", "   ", "bad..host", "-bad.example.com", "evil.com/path", "foo bar"}
	for _, in := range invalid {
		if got, ok := NormalizeHost(in); ok {
			t.Errorf("NormalizeHost(%q) = (%q, true), want invalid", in, got)
		}
	}
}

func TestMiddlewareAttachesCanonicalTenant(t *testing.T) {
	resolver := StaticResolver{
		TenantID:      "00000000-0000-0000-0000-000000000001",
		CanonicalHost: "erp.kopinusantara.id",
		Mode:          "self_hosted",
	}

	var got Info
	var ok bool
	h := Middleware(resolver, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = FromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "http://attacker.example.com:8080/api/v1/ping", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !ok || got.TenantID != resolver.TenantID || got.Host != resolver.CanonicalHost {
		t.Fatalf("unexpected tenant context: ok=%v info=%+v", ok, got)
	}
}

func TestMiddlewareRejectsInvalidHost(t *testing.T) {
	resolver := StaticResolver{
		TenantID:      "00000000-0000-0000-0000-000000000001",
		CanonicalHost: "localhost",
		Mode:          "self_hosted",
	}
	h := Middleware(resolver, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "http://localhost/", nil)
	req.Host = "bad..host"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestMiddlewareRejectsMissingTenant(t *testing.T) {
	h := Middleware(StaticResolver{}, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "http://unknown.example.com/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
