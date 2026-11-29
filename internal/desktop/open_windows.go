//go:build windows

package desktop

import (
	"os/exec"
	"strings"
	"syscall"
)

// OpenPath opens a file or folder with its default application.
func OpenPath(p string) error {
	return startExplorer(`explorer.exe "` + p + `"`)
}

// RevealPath shows a file selected in Explorer.
func RevealPath(p string) error {
	return startExplorer(`explorer.exe /select,"` + p + `"`)
}

func startExplorer(cmdline string) error {
	// Paths built from torrent metadata can contain a quote even though no real
	// file can; one would end the quoted path and pass explorer extra arguments.
	if strings.ContainsAny(cmdline[len("explorer.exe"):], "\x00\n\r") || strings.Count(cmdline, `"`) != 2 {
		return syscall.EINVAL
	}
	cmd := exec.Command("explorer.exe")
	// With no quote inside the path, quoting it keeps explorer's unusual
	// /select, syntax intact.
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: cmdline}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
