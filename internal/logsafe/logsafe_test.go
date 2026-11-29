package logsafe

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestSecretsStayOutOfTheLog(t *testing.T) {
	for _, raw := range []string{
		"https://tracker.example/rss.php?passkey=SECRET&cat=1", // private-tracker feed
		"https://api.telegram.org/botSECRET/sendMessage",       // bot token in the path
		"https://user:SECRET@feeds.example/x",                  // credentials
	} {
		if got := URL(raw); strings.Contains(got, "SECRET") || !strings.Contains(got, "://") {
			t.Errorf("URL(%q) = %q", raw, got)
		}
		err := fmt.Errorf("download .torrent: %w", &url.Error{Op: "Get", URL: raw, Err: errors.New("timeout")})
		if got := Err(err); strings.Contains(got, "SECRET") || !strings.Contains(got, "timeout") {
			t.Errorf("Err kept the secret or lost the cause: %q", got)
		}
	}
	if got := URL("not a url"); strings.Contains(got, "not a url") {
		t.Errorf("unparsable address logged: %q", got)
	}
}

func TestString(t *testing.T) {
	if got := String("a\nlevel=ERROR msg=fake\r\x1b[31mb"); got != "a level=ERROR msg=fake [31mb" {
		t.Fatalf("%q", got)
	}
	if Err(nil) != "" || Err(errors.New("x\ny")) != "x y" {
		t.Fatal("Err")
	}
}
