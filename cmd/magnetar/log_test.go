package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLogStaysBounded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "magnetar.log")
	os.WriteFile(path, bytes.Repeat([]byte("x"), 2500), 0o600) // left over, already too big
	l, err := openLog(path, 1000)
	if err != nil {
		t.Fatal(err)
	}
	line := append(bytes.Repeat([]byte("y"), 99), '\n')
	for range 55 {
		if _, err := l.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	l.close()
	for _, p := range []string{path, path + ".1"} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Size() > 1000 {
			t.Errorf("%s is %d bytes, over the limit", filepath.Base(p), fi.Size())
		}
	}
}
