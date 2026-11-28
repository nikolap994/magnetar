package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestShareStoreExpiresAndRevokesLinks(t *testing.T) {
	now := time.Now()
	shares := newShareStore()
	token, expiresAt, err := shares.add(strings.Repeat("a", 40), 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if !validShareToken(token) || !expiresAt.Equal(now.Add(shareTTL)) {
		t.Fatalf("unexpected token or expiry: %q, %v", token, expiresAt)
	}
	if _, ok := shares.get(token, now); !ok {
		t.Fatal("new share was not found")
	}
	if _, ok := shares.get(token, expiresAt); ok {
		t.Fatal("expired share was still available")
	}
	token, _, err = shares.add(strings.Repeat("b", 40), 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if !shares.delete(token) {
		t.Fatal("share was not revoked")
	}
	if _, ok := shares.get(token, now); ok {
		t.Fatal("revoked share was still available")
	}
}

func TestPrivateLANContainsOnlyMatchingPrivateSubnets(t *testing.T) {
	_, lan, err := net.ParseCIDR("192.168.10.0/24")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		ip   string
		want bool
	}{
		{"192.168.10.22", true},
		{"192.168.11.22", false},
		{"203.0.113.22", false},
	} {
		if got := privateLANContains(net.ParseIP(tt.ip), []*net.IPNet{lan}); got != tt.want {
			t.Errorf("privateLANContains(%q) = %v, want %v", tt.ip, got, tt.want)
		}
	}
}

func TestShareCreationRequiresLANAccess(t *testing.T) {
	s, keys := newTestServer(t)
	req := httptest.NewRequest("POST", "/api/shares", strings.NewReader(`{"hash":"`+strings.Repeat("a", 40)+`","index":0}`))
	req.Host = "127.0.0.1:8899"
	req.RemoteAddr = "127.0.0.1:5000"
	req.Header.Set(csrfHeader, "1")
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: keys.NewSession()})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "enable local network access") {
		t.Fatalf("got %d %s, want network-access guidance", rec.Code, rec.Body.String())
	}
}

func TestShareDownloadRejectsClientsOutsideLAN(t *testing.T) {
	s, _ := newTestServer(t)
	token, _, err := s.shares.add(strings.Repeat("a", 40), 0, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	rec := do(s, "GET", "/share/"+token, func(r *http.Request) {
		r.RemoteAddr = "203.0.113.22:5000"
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("got %d %s, want 403", rec.Code, rec.Body.String())
	}
}
