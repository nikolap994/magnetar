package engine

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anacrolix/torrent"

	"github.com/nikolap994/magnetar/internal/config"
)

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
	if PrivateLANClient("203.0.113.22:4000") || PrivateLANClient("garbage") {
		t.Error("a public or malformed address passed as LAN")
	}
}

func TestBindIPKillSwitch(t *testing.T) {
	s := config.Defaults()
	s.BindInterface = "magnetar-test-missing0"
	ip, killed, err := bindIP(s)
	if err == nil || !killed || !ip.Equal(killSwitchIP) {
		t.Fatalf("missing interface must engage the kill switch: ip=%v killed=%v err=%v", ip, killed, err)
	}

	s.BindInterface, s.BindAddress = "", "10.8.0.2"
	if ip, killed, _ := bindIP(s); killed || !ip.Equal(net.ParseIP("10.8.0.2")) {
		t.Fatalf("bind address: %v %v", ip, killed)
	}
	s.BindAddress = ""
	if ip, _, _ := bindIP(s); ip != nil {
		t.Fatalf("no binding expected, got %v", ip)
	}
}

func TestApplyProxyPeersDisablesUDP(t *testing.T) {
	s := config.Defaults()
	s.ProxyType, s.ProxyHost, s.ProxyPort, s.ProxyPeers = config.ProxySOCKS5, "127.0.0.1", 1080, true
	cfg := torrent.NewDefaultClientConfig()
	applyProxy(cfg, s)
	if cfg.HTTPProxy == nil || cfg.DialForPeerConns || !cfg.NoDHT || !cfg.DisableUTP {
		t.Fatal("proxying peers must route HTTP through the proxy and turn off direct/UDP traffic")
	}
	if _, err := cfg.TrackerListenPacket("udp", ""); err == nil {
		t.Fatal("UDP trackers must be refused")
	}
	if proxyDialer(s, nil) == nil {
		t.Fatal("expected a SOCKS5 peer dialer")
	}
	s.ProxyPeers = false
	if proxyDialer(s, nil) != nil {
		t.Fatal("no peer dialer without ProxyPeers")
	}
}

func TestHTTPClientRefusesLinkLocal(t *testing.T) {
	for _, addr := range []string{"169.254.169.254:80", "[fe80::1]:80", "224.0.0.1:80", "0.0.0.0:80"} {
		if err := refuseSpecialAddrs("tcp", addr, nil); err == nil {
			t.Errorf("%s allowed", addr)
		}
	}
	for _, addr := range []string{"127.0.0.1:9117", "192.168.1.10:8080", "93.184.216.34:443"} {
		if err := refuseSpecialAddrs("tcp", addr, nil); err != nil {
			t.Errorf("%s refused: %v", addr, err)
		}
	}
}

// A redirect must not hand the next site the previous address (with its
// passkey or API key) as the Referer.
func TestHTTPClientSendsNoReferer(t *testing.T) {
	var got string
	next := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.Header.Get("Referer") }))
	defer next.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, next.URL+"/file.torrent", http.StatusFound)
	}))
	defer first.Close()
	resp, err := (&Engine{}).HTTPClient().Get(first.URL + "/rss?passkey=SECRET")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got != "" {
		t.Fatalf("Referer sent: %q", got)
	}
}

func TestShortError(t *testing.T) {
	got := shortError(`Get "http://t.example/announce?info_hash=x": context deadline exceeded`)
	if got != "context deadline exceeded" {
		t.Fatalf("%q", got)
	}
	if got := shortError("write error: write error: lookup t on 1.1.1.1:53: no such host"); got != "lookup t on 1.1.1.1:53: no such host" {
		t.Fatalf("%q", got)
	}
}
