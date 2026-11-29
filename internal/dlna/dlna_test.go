package dlna

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/nikolap994/magnetar/internal/config"
	"github.com/nikolap994/magnetar/internal/engine"
)

func TestBrowseAndStream(t *testing.T) {
	s := config.Defaults()
	s.DownloadDir, s.ListenPort, s.QueueEnabled = t.TempDir(), 0, false
	s.EnableDHT, s.EnableUPnP, s.EnableUTP = false, false, false
	eng, err := engine.New(s, t.TempDir(), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	info := metainfo.Info{Name: "Movie", PieceLength: 1 << 14, Pieces: make([]byte, 40),
		Files: []metainfo.FileInfo{{Path: []string{"movie.mkv"}, Length: 20000}, {Path: []string{"notes.nfo"}, Length: 100}}}
	ib, _ := bencode.Marshal(info)
	var buf bytes.Buffer
	(&metainfo.MetaInfo{InfoBytes: ib}).Write(&buf)
	hash, err := eng.Add(engine.AddOptions{TorrentFile: buf.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	srv := New(eng, slog.New(slog.DiscardHandler), 8901, "Living room")

	start := "0"
	browse := func(id, flag string) string {
		body := `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Browse xmlns:u="urn:schemas-upnp-org:service:ContentDirectory:1"><ObjectID>` +
			id + `</ObjectID><BrowseFlag>` + flag + `</BrowseFlag><Filter>*</Filter><StartingIndex>` + start + `</StartingIndex><RequestedCount>0</RequestedCount><SortCriteria></SortCriteria></u:Browse></s:Body></s:Envelope>`
		req := httptest.NewRequest("POST", "/dlna/control/cds", strings.NewReader(body))
		req.Host = "192.168.1.5:8901"
		req.Header.Set("SOAPACTION", `"urn:schemas-upnp-org:service:ContentDirectory:1#Browse"`)
		w := httptest.NewRecorder()
		srv.handleCDS(w, req)
		b, _ := io.ReadAll(w.Body)
		return string(b)
	}
	root := browse("0", "BrowseDirectChildren")
	if !strings.Contains(root, "t:"+hash) || !strings.Contains(root, "Movie") {
		t.Fatalf("root: %s", root)
	}
	items := browse("t:"+hash, "BrowseDirectChildren")
	if !strings.Contains(items, "movie.mkv") || strings.Contains(items, "notes.nfo") ||
		!strings.Contains(items, "http://192.168.1.5:8901/dlna/media/"+hash+"/0") || !strings.Contains(items, "videoItem") {
		t.Fatalf("items: %s", items)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/dlna/desc.xml", nil)
	srv.handleDesc(w, r)
	if !strings.Contains(w.Body.String(), "Living room") || !strings.Contains(w.Body.String(), "MediaServer:1") {
		t.Fatal("device description")
	}
	// Only media is streamed: the .nfo file is refused.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /dlna/media/{hash}/{index}", srv.handleMedia)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/dlna/media/"+hash+"/1", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("nfo served: %d", w.Code)
	}
	// A file the user skipped is not streamed: reading ahead would download it.
	if err := eng.SetFilePriority(hash, []int{0}, engine.PrioritySkip); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/dlna/media/"+hash+"/0", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("skipped file served: %d", w.Code)
	}
	// StartingIndex comes from the network: a negative one must not panic.
	start = "-1"
	if root := browse("0", "BrowseDirectChildren"); !strings.Contains(root, "BrowseResponse") {
		t.Fatalf("negative start: %s", root)
	}
}

// Discovery answers and device descriptions come from anything on the network:
// only the answering device's own addresses are followed.
func TestCastTrustsOnlyTheAnsweringDevice(t *testing.T) {
	ip := net.ParseIP("192.168.1.40")
	if !atHost("http://192.168.1.40:9197/dmr", ip) || atHost("http://169.254.169.254/latest", ip) || atHost("file:///etc/passwd", ip) {
		t.Fatal("LOCATION must point at the device that answered")
	}
	for control, onDevice := range map[string]bool{"/upnp/control/AVTransport1": true, "http://203.0.113.5/evil": false} {
		body := `<root><device><friendlyName>TV</friendlyName><UDN>uuid:1</UDN><serviceList><service>` +
			`<serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType><controlURL>` + control +
			`</controlURL></service></serviceList></device></root>`
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, body) }))
		r, err := describe(context.Background(), srv.Client(), srv.URL+"/desc.xml")
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		if got := r.controlURL != "" && strings.HasPrefix(r.controlURL, srv.URL); got != onDevice || (!onDevice && r.controlURL != "") {
			t.Errorf("controlURL %q became %q", control, r.controlURL)
		}
	}
}

func TestMediaServerAnswersOnlyTheLAN(t *testing.T) {
	h := lanOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for addr, want := range map[string]int{
		"203.0.113.9:5000": http.StatusForbidden, "[2001:db8::1]:5000": http.StatusForbidden, // the internet
		"127.0.0.1:5000": http.StatusOK, "[::1]:5000": http.StatusOK, // a player on this computer
	} {
		r := httptest.NewRequest("GET", "/dlna/desc.xml", nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", addr, w.Code, want)
		}
	}
}
