//go:build windows

package desktop

import "testing"

func TestExplorerRefusesQuotesInPaths(t *testing.T) {
	// A torrent file name can carry a quote; it must not reach explorer's command line.
	for _, p := range []string{`C:\dl\x" C:\dl\payload.exe "`, `C:\dl\a"b.txt`, "C:\\dl\\a\nb.txt"} {
		if err := OpenPath(p); err == nil {
			t.Errorf("OpenPath(%q) was not refused", p)
		}
		if err := RevealPath(p); err == nil {
			t.Errorf("RevealPath(%q) was not refused", p)
		}
	}
}
