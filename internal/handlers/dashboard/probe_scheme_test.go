package dashboard

import (
	"testing"

	internalproxy "9router/proxy/internal/proxy"
)

// The pool test endpoint and the request path must agree on which proxy URLs
// are dialable, because it is the same decision made twice. This endpoint used
// to build its own transport (`&http.Transport{Proxy: http.ProxyURL(...)}`),
// which accepted any scheme url.Parse accepted and dialled without the SSRF
// dialer's proxy exemption. It now calls proxy.NewSafeTransportForProxy, so the
// scheme decision lives in one place and cannot drift.
func TestPoolProbeSharesSchemeDecision(t *testing.T) {
	tests := []struct {
		name        string
		target      string
		wantDial    bool
		wantMessage string
	}{
		{
			name:     "a socks5 pool is probeable",
			target:   "socks5://user:pass@127.0.0.1:1080",
			wantDial: true,
		},
		{
			name:     "a socks5h pool is probeable",
			target:   "socks5h://user:pass@127.0.0.1:1080",
			wantDial: true,
		},
		{
			name:     "an http pool is probeable",
			target:   "http://proxy.example:8080",
			wantDial: true,
		},
		{
			// Refused with a readable reason rather than a dial error, so an
			// operator sees the actual problem.
			name:        "an undialable scheme is refused",
			target:      "quic://127.0.0.1:7777",
			wantDial:    false,
			wantMessage: "unsupported proxy protocol in quic",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, msg := poolProbeTransport(tt.target)
			if !tt.wantDial {
				if got != nil {
					t.Fatalf("transport = %v, want nil", got)
				}
				if msg != tt.wantMessage {
					t.Errorf("message = %q, want %q", msg, tt.wantMessage)
				}
				return
			}
			if msg != "" {
				t.Fatalf("unexpected refusal: %q", msg)
			}
			if got == nil {
				t.Fatal("a dialable proxy must produce a probe transport")
			}
			// The fork's transports keep t.Proxy nil by design and tunnel the
			// proxy inside DialTLSContext (internal/proxy/utls_dialer.go), so
			// the assignment is read back from the registry, not the field.
			if got.Proxy != nil {
				t.Fatal("fork probe transport must keep t.Proxy nil; the proxy is dialed in DialTLSContext")
			}
			if got.DialTLSContext == nil {
				t.Fatal("probe transport must carry the uTLS dialer")
			}
			if u := internalproxy.TransportProxyURL(got); u != tt.target {
				t.Errorf("dials %q, want %q", u, tt.target)
			}
			// The SSRF dialer must survive: a probe without it would reach a
			// private target the request path blocks.
			if got.DialContext == nil {
				t.Error("probe transport must keep the SSRF dialer")
			}
		})
	}
}
