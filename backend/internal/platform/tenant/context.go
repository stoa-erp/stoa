package tenant

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
)

type ctxKey struct{}

// Info identifies the resolved tenant attached to an incoming request.
type Info struct {
	TenantID string
	Host     string
	Mode     string // self_hosted | shared_cell | dedicated_silo
}

// Resolver maps a validated request hostname to a tenant Info record.
type Resolver interface {
	ResolveByHost(ctx context.Context, host string) (Info, bool, error)
}

// WithInfo stores tenant Info in the request context.
func WithInfo(ctx context.Context, info Info) context.Context {
	return context.WithValue(ctx, ctxKey{}, info)
}

// FromContext extracts tenant Info from ctx if present.
func FromContext(ctx context.Context) (Info, bool) {
	info, ok := ctx.Value(ctxKey{}).(Info)
	return info, ok
}

// NormalizeHost strips port numbers, removes a single trailing dot, lowercases,
// and validates basic RFC hostname/IP syntax. Returns ("", false) if invalid.
func NormalizeHost(raw string) (string, bool) {
	h := strings.TrimSpace(raw)
	if h == "" {
		return "", false
	}
	if hostOnly, _, err := net.SplitHostPort(h); err == nil {
		h = hostOnly
	}
	h = strings.TrimSuffix(h, ".")
	h = strings.ToLower(h)
	if h == "" || len(h) > 253 {
		return "", false
	}
	if net.ParseIP(h) != nil {
		return h, true
	}
	labels := strings.Split(h, ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return "", false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			valid := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-'
			if !valid {
				return "", false
			}
		}
	}
	return h, true
}

// Middleware resolves the active tenant from the HTTP Host header and attaches it to context.
func Middleware(resolver Resolver, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, ok := NormalizeHost(r.Host)
			if !ok {
				http.Error(w, "invalid host header", http.StatusBadRequest)
				return
			}
			info, found, err := resolver.ResolveByHost(r.Context(), host)
			if err != nil {
				if logger != nil {
					logger.Error("tenant lookup failed", "host", host, "error", err)
				}
				http.Error(w, "tenant lookup failed", http.StatusInternalServerError)
				return
			}
			if !found {
				http.Error(w, "unknown tenant host", http.StatusNotFound)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithInfo(r.Context(), info)))
		})
	}
}

// StaticResolver is used in self-hosted and dedicated-silo single-tenant deployments.
// It pins Host to CanonicalHost so untrusted request Host headers are never echoed into URLs.
type StaticResolver struct {
	TenantID      string
	CanonicalHost string
	Mode          string
}

// ResolveByHost returns the configured single tenant with its canonical host.
func (s StaticResolver) ResolveByHost(_ context.Context, _ string) (Info, bool, error) {
	if s.TenantID == "" || s.CanonicalHost == "" {
		return Info{}, false, nil
	}
	return Info{
		TenantID: s.TenantID,
		Host:     s.CanonicalHost,
		Mode:     s.Mode,
	}, true, nil
}
