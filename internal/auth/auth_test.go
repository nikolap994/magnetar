package auth

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLimiterBoundsMap(t *testing.T) {
	l := NewLimiter()
	old := time.Now().Add(-time.Hour) // older than failureWindow
	for i := 0; i < maxTrackedClients; i++ {
		l.attempts[strconv.Itoa(i)] = []time.Time{old}
	}
	l.Fail("fresh-client") // over the cap with a new address -> sweeps the stale ones
	if n := len(l.attempts); n != 1 {
		t.Fatalf("map not swept: have %d entries, want 1", n)
	}
	if !l.Allowed("fresh-client") {
		t.Error("fresh client should still be allowed after one failure")
	}
}

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$") {
		t.Fatalf("unexpected hash format %q", h)
	}
	if !VerifyPassword(h, "correct horse battery") {
		t.Fatal("valid password rejected")
	}
	if VerifyPassword(h, "wrong password") {
		t.Fatal("invalid password accepted")
	}
	if VerifyPassword("garbage", "x") {
		t.Fatal("garbage hash accepted")
	}
}

func TestPasswordTooShort(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("expected error for short password")
	}
}

func TestLaunchTokenSingleUse(t *testing.T) {
	k, err := LoadKeyring(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tok := k.NewLaunchToken()
	if !k.ConsumeLaunchToken(tok) {
		t.Fatal("fresh token rejected")
	}
	if k.ConsumeLaunchToken(tok) {
		t.Fatal("token reused")
	}
	if k.ConsumeLaunchToken(tok[:len(tok)-2] + "AA") {
		t.Fatal("tampered token accepted")
	}
}

func TestTokensBoundToSecret(t *testing.T) {
	a, _ := LoadKeyring(t.TempDir())
	b, _ := LoadKeyring(t.TempDir())
	if b.ConsumeLaunchToken(a.NewLaunchToken()) {
		t.Fatal("token from another keyring accepted")
	}
	if b.ValidSession(a.NewSession(""), "") {
		t.Fatal("session from another keyring accepted")
	}
}

func TestSession(t *testing.T) {
	k, _ := LoadKeyring(t.TempDir())
	s := k.NewSession("")
	if !k.ValidSession(s, "") {
		t.Fatal("valid session rejected")
	}
	for _, bad := range []string{"", ".", "abc.def", s + "x", "x" + s} {
		if k.ValidSession(bad, "") {
			t.Fatalf("invalid session %q accepted", bad)
		}
	}
}

// Changing the password must sign out every session made with the old one.
func TestSessionEndsWithThePassword(t *testing.T) {
	k, _ := LoadKeyring(t.TempDir())
	oldHash, _ := HashPassword("first password")
	newHash, _ := HashPassword("second password")
	s := k.NewSession(oldHash)
	if !k.ValidSession(s, oldHash) {
		t.Fatal("valid session rejected")
	}
	if k.ValidSession(s, newHash) || k.ValidSession(s, "") {
		t.Fatal("session outlived the password it was made with")
	}
	if k.ValidSession(k.NewSession(""), newHash) {
		t.Fatal("a session from before the password was set still works")
	}
}

func TestKeyringPersists(t *testing.T) {
	dir := t.TempDir()
	a, _ := LoadKeyring(dir)
	b, _ := LoadKeyring(dir)
	if !b.ValidSession(a.NewSession(""), "") {
		t.Fatal("keyring not persisted")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter()
	for range maxFailures {
		if !l.Allowed("1.2.3.4") {
			t.Fatal("blocked too early")
		}
		l.Fail("1.2.3.4")
	}
	if l.Allowed("1.2.3.4") {
		t.Fatal("not blocked after max failures")
	}
	if !l.Allowed("5.6.7.8") {
		t.Fatal("other address blocked")
	}
	l.Reset("1.2.3.4")
	if !l.Allowed("1.2.3.4") {
		t.Fatal("reset did not unblock")
	}
}
