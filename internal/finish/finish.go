// Package finish runs what the user asked for when downloads complete: a
// command per finished download, and quitting, sleeping or shutting down once
// nothing is left to download (after a cancellable countdown).
package finish

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/nikolap994/magnetar/internal/logsafe"
)

// Countdown is how long the user has to cancel a power action.
const Countdown = 60 * time.Second

// Torrent describes a finished download for the command placeholders.
type Torrent struct {
	Name, Hash, SavePath, Category string
	Tags                           []string
}

// Expand splits a command line into arguments (double or single quotes
// group words) and fills in the placeholders:
//
//	%N name  %F content path (file or folder)  %D save folder
//	%I info hash  %L category  %G tags (comma separated)
//
// No shell is involved, so names cannot add arguments or commands. The program
// itself must be the user's own: a placeholder there would run torrent content.
func Expand(cmdline string, t Torrent) ([]string, error) {
	args, _, err := expand(cmdline, t)
	return args, err
}

// expand is Expand that also returns the values it took from the torrent.
func expand(cmdline string, t Torrent) (args, inserted []string, err error) {
	tmpl, err := split(cmdline)
	if err != nil {
		return nil, nil, err
	}
	v := map[byte]string{'N': t.Name, 'F': filepath.Join(t.SavePath, t.Name), 'D': t.SavePath,
		'I': t.Hash, 'L': t.Category, 'G': strings.Join(t.Tags, ",")}
	for i, a := range tmpl {
		s, used := fill(a, v)
		if i == 0 && len(used) > 0 {
			return nil, nil, errors.New("the program to run must be your own, not a file from the torrent")
		}
		args = append(args, s)
		inserted = append(inserted, used...)
	}
	return args, inserted, nil
}

// fill replaces the placeholders in arg ("%%" is a literal %) and returns the
// values it inserted.
func fill(arg string, v map[byte]string) (string, []string) {
	var b strings.Builder
	var used []string
	for i := 0; i < len(arg); i++ {
		if arg[i] == '%' && i+1 < len(arg) {
			if arg[i+1] == '%' {
				b.WriteByte('%')
				i++
				continue
			}
			if s, ok := v[arg[i+1]]; ok {
				b.WriteString(s)
				used = append(used, s)
				i++
				continue
			}
		}
		b.WriteByte(arg[i])
	}
	return b.String(), used
}

// batchUnsafe are the characters cmd.exe acts on. Windows runs .bat and .cmd
// files through cmd.exe, which reads the whole command line again, so a
// torrent named `x" & calc & "` would start calc there.
const batchUnsafe = "\"%&|<>^!\r\n"

// checkBatch refuses torrent values that a batch file cannot receive safely.
// A program without an extension counts as one: Windows resolves a relative
// path only when starting it, and it may turn out to be a .bat.
func checkBatch(goos, program string, inserted []string) error {
	ext := strings.ToLower(filepath.Ext(program))
	if goos != "windows" || (ext != ".bat" && ext != ".cmd" && ext != "") {
		return nil
	}
	for _, v := range inserted {
		if strings.ContainsAny(v, batchUnsafe) {
			return errors.New(`not passed to the batch file: it contains characters cmd.exe would run as commands; read the MAGNETAR_TORRENT_* environment variables instead (with "setlocal EnableDelayedExpansion", as !MAGNETAR_TORRENT_NAME!)`)
		}
	}
	return nil
}

// headBuffer keeps the first bytes a command prints, enough for the log; a
// chatty program running for an hour must not fill memory.
type headBuffer struct{ b []byte }

func (h *headBuffer) Write(p []byte) (int, error) {
	if room := 500 - len(h.b); room > 0 {
		h.b = append(h.b, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

func split(s string) ([]string, error) {
	var args []string
	var cur strings.Builder
	var quote rune
	inArg := false
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, inArg = r, true
		case r == ' ' || r == '\t':
			if inArg {
				args = append(args, cur.String())
				cur.Reset()
				inArg = false
			}
		default:
			cur.WriteRune(r)
			inArg = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unclosed quote in the command")
	}
	if inArg {
		args = append(args, cur.String())
	}
	return args, nil
}

// RunCommand starts the user's command for a finished download without
// waiting for it; it is stopped after an hour.
func RunCommand(log *slog.Logger, cmdline string, t Torrent) {
	if strings.TrimSpace(cmdline) == "" {
		return
	}
	args, inserted, err := expand(cmdline, t)
	if err == nil && len(args) == 0 {
		err = errors.New("the command is empty")
	}
	if err != nil {
		log.Warn("command after download", "name", logsafe.String(t.Name), "err", logsafe.Err(err))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...) //nolint:gosec // the user's own command, set on this computer only
	cmd.Dir = t.SavePath
	// Check the program exec resolved (PATH, and on Windows the .bat/.exe
	// extension), which is the one that will run.
	err = cmd.Err
	if err == nil {
		err = checkBatch(runtime.GOOS, cmd.Path, inserted)
	}
	if err != nil {
		cancel()
		log.Warn("command after download", "name", logsafe.String(t.Name), "err", logsafe.Err(err))
		return
	}
	// The same values as the placeholders, for scripts: an environment
	// variable is never read as part of a command line.
	cmd.Env = append(os.Environ(), "MAGNETAR_TORRENT_NAME="+t.Name,
		"MAGNETAR_TORRENT_PATH="+filepath.Join(t.SavePath, t.Name), "MAGNETAR_TORRENT_SAVE_PATH="+t.SavePath,
		"MAGNETAR_TORRENT_HASH="+t.Hash, "MAGNETAR_TORRENT_CATEGORY="+t.Category,
		"MAGNETAR_TORRENT_TAGS="+strings.Join(t.Tags, ","))
	go func() {
		defer cancel()
		var out headBuffer
		cmd.Stdout, cmd.Stderr = &out, &out // one writer: exec then writes from one goroutine
		if err := cmd.Run(); err != nil {
			log.Warn("command after download failed", "name", logsafe.String(t.Name), "err", logsafe.Err(err),
				"output", logsafe.String(string(out.b)))
			return
		}
		log.Info("command after download finished", "name", logsafe.String(t.Name))
	}()
}

// Runner holds the pending power action.
type Runner struct {
	mu      sync.Mutex
	action  string
	until   time.Time
	cancel  context.CancelFunc
	quit    func()
	log     *slog.Logger
	execute func(action string) error // replaced in tests
}

// New creates a runner; quit stops Magnetar.
func New(log *slog.Logger, quit func()) *Runner {
	return &Runner{log: log, quit: quit, execute: powerAction}
}

// Pending reports the scheduled action and when it happens ("" if none).
func (r *Runner) Pending() (string, time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.action, r.until
}

// Schedule starts the countdown for action ("quit", "sleep", "shutdown").
func (r *Runner) Schedule(action string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil || action == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.action, r.until, r.cancel = action, time.Now().Add(Countdown), cancel
	go func() {
		defer cancel()
		select {
		case <-ctx.Done():
			return
		case <-time.After(Countdown):
		}
		r.mu.Lock()
		if ctx.Err() != nil { // cancelled just as the countdown ended: the cancel wins
			r.mu.Unlock()
			return
		}
		r.action, r.cancel = "", nil
		r.mu.Unlock()
		r.log.Info("downloads finished", "action", action)
		if action == "quit" {
			r.quit()
			return
		}
		if err := r.execute(action); err != nil {
			r.log.Error("could not "+action, "err", err)
		}
	}()
}

// Cancel stops a pending countdown.
func (r *Runner) Cancel() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	r.action, r.cancel = "", nil
}

// powerAction puts the computer to sleep or shuts it down.
func powerAction(action string) error {
	var cmd []string
	switch runtime.GOOS + "/" + action {
	case "windows/shutdown":
		cmd = []string{"shutdown", "/s", "/t", "0"}
	case "windows/sleep":
		cmd = []string{"rundll32.exe", "powrprof.dll,SetSuspendState", "0,1,0"}
	case "darwin/shutdown":
		cmd = []string{"osascript", "-e", `tell application "System Events" to shut down`}
	case "darwin/sleep":
		cmd = []string{"pmset", "sleepnow"}
	case "linux/shutdown":
		cmd = []string{"systemctl", "poweroff"}
	case "linux/sleep":
		cmd = []string{"systemctl", "suspend"}
	default:
		return errors.New("not supported on this system")
	}
	if os.Getenv("MAGNETAR_CONTAINER") != "" {
		return errors.New("power actions are not available in a container")
	}
	return exec.Command(cmd[0], cmd[1:]...).Run()
}
