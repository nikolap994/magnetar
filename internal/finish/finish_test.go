package finish

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
)

func TestExpand(t *testing.T) {
	tor := Torrent{Name: `My "Show"; rm -rf ~`, Hash: "abc", SavePath: "/dl", Category: "TV", Tags: []string{"a", "b"}}
	args, err := Expand(`notify-send 'Done: %N' "%F" --tags=%G 100%%`, tor)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"notify-send", `Done: My "Show"; rm -rf ~`, filepath.Join("/dl", `My "Show"; rm -rf ~`), "--tags=a,b", "100%"}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q", args)
	}
	if _, err := Expand(`echo "open`, tor); err == nil {
		t.Fatal("unclosed quote accepted")
	}
}

func TestExpandKeepsTheProgramYours(t *testing.T) {
	tor := Torrent{Name: "evil.exe", SavePath: "/dl"}
	if _, err := Expand(`%F --run`, tor); err == nil {
		t.Fatal("a file from the torrent was accepted as the program")
	}
	if args, err := Expand(`echo %%N`, tor); err != nil || args[1] != "%N" {
		t.Fatalf("%%%%N must stay a literal %%N: %q %v", args, err)
	}
}

func TestCheckBatch(t *testing.T) {
	inject := []string{`x" & calc & "`}
	if err := checkBatch("windows", `C:\scripts\done.bat`, inject); err == nil {
		t.Error("a name that runs commands in cmd.exe reached a .bat file")
	}
	if err := checkBatch("windows", `C:\scripts\done.CMD`, []string{"100% done"}); err == nil {
		t.Error("% must be refused too: cmd.exe expands %VARIABLES%")
	}
	if err := checkBatch("windows", `scripts\done`, inject); err == nil {
		t.Error("a path Windows resolves only when starting may be a .bat")
	}
	for _, ok := range []struct{ goos, prog string }{
		{"windows", `C:\scripts\done.exe`}, {"linux", "/home/u/done.bat"}, {"windows", `C:\scripts\done.bat`},
	} {
		vals := inject
		if ok.prog == `C:\scripts\done.bat` {
			vals = []string{"Plain Name 2024"}
		}
		if err := checkBatch(ok.goos, ok.prog, vals); err != nil {
			t.Errorf("%s %s: %v", ok.goos, ok.prog, err)
		}
	}
}

func TestHeadBufferIsBounded(t *testing.T) {
	var h headBuffer
	for range 1000 {
		if n, err := h.Write([]byte("0123456789")); n != 10 || err != nil {
			t.Fatal("writes must look complete to the program")
		}
	}
	if len(h.b) != 500 {
		t.Fatalf("kept %d bytes", len(h.b))
	}
}

func TestCancel(t *testing.T) {
	ran := ""
	r := New(slog.New(slog.DiscardHandler), func() { ran = "quit" })
	r.execute = func(a string) error { ran = a; return nil }
	r.Schedule("shutdown")
	if a, until := r.Pending(); a != "shutdown" || until.IsZero() {
		t.Fatalf("pending %q", a)
	}
	r.Cancel()
	if a, _ := r.Pending(); a != "" || ran != "" {
		t.Fatalf("after cancel: pending %q ran %q", a, ran)
	}
}
