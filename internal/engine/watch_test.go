package engine

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/nikolap994/magnetar/internal/config"
)

// A read-only watch folder: the file cannot be renamed, so it must be skipped
// afterwards instead of being re-read and logged on every scan.
func TestReadOnlyWatchDirIsHandledOnce(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions that apply to this user")
	}
	var logs bytes.Buffer
	s := config.Defaults()
	s.DownloadDir, s.ListenPort = t.TempDir(), 0
	s.EnableDHT, s.EnableLSD, s.EnableUPnP, s.EnableUTP = false, false, false, false
	e, err := New(s, t.TempDir(), slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	dir := t.TempDir()
	info := metainfo.Info{Name: "a.bin", Length: 1 << 14, PieceLength: 1 << 14, Pieces: make([]byte, 20)}
	ib, _ := bencode.Marshal(info)
	var buf bytes.Buffer
	(&metainfo.MetaInfo{InfoBytes: ib}).Write(&buf)
	p := filepath.Join(dir, "a.torrent")
	os.WriteFile(p, buf.Bytes(), 0o600)
	old := time.Now().Add(-time.Minute)
	os.Chtimes(p, old, old)
	os.Chmod(dir, 0o500)
	defer os.Chmod(dir, 0o700)

	for range 3 {
		e.scanWatchDir(dir, "", true)
	}
	if n := strings.Count(logs.String(), "watch folder rename"); n != 1 {
		t.Fatalf("rename failure logged %d times, want once:\n%s", n, logs.String())
	}
	if l := e.List(); len(l) != 1 {
		t.Fatalf("list: %+v", l)
	}
}

func TestScanWatchDir(t *testing.T) {
	e := offlineEngine(t, config.Defaults())
	dir := t.TempDir()
	info := metainfo.Info{Name: "a.bin", Length: 1 << 14, PieceLength: 1 << 14, Pieces: make([]byte, 20)}
	ib, _ := bencode.Marshal(info)
	var buf bytes.Buffer
	(&metainfo.MetaInfo{InfoBytes: ib}).Write(&buf)
	old := time.Now().Add(-time.Minute)
	write := func(name string, data []byte) {
		p := filepath.Join(dir, name)
		os.WriteFile(p, data, 0o600)
		os.Chtimes(p, old, old)
	}
	write("good.torrent", buf.Bytes())
	write("bad.torrent", []byte("not bencode"))
	write("notes.txt", []byte("ignore me"))
	fresh := filepath.Join(dir, "fresh.torrent")
	os.WriteFile(fresh, buf.Bytes(), 0o600) // still being written: wait

	if n := e.scanWatchDir(dir, "", true); n != 1 {
		t.Fatalf("added %d, want 1", n)
	}
	for _, name := range []string{"good.torrent.added", "bad.torrent.invalid", "notes.txt", "fresh.torrent"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if l := e.List(); len(l) != 1 || l[0].State != StatePaused {
		t.Fatalf("list: %+v", l)
	}
	// The same torrent again counts as handled, not invalid.
	os.Chtimes(fresh, old, old)
	e.scanWatchDir(dir, "", true)
	if _, err := os.Stat(fresh + ".added"); err != nil {
		t.Fatal("duplicate should be marked .added")
	}
}
