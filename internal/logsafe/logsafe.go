// Package logsafe cleans untrusted text (torrent names, feed titles, error
// messages) before it is written to the log, so it cannot forge log lines, and
// keeps secrets carried in addresses out of it.
package logsafe

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// String replaces line breaks and drops other control characters.
func String(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, s)
}

// Err is String for an error message ("" for nil). An address inside it is
// shortened to its host, as URL does.
func Err(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	var ue *url.Error
	if errors.As(err, &ue) {
		// url.Error prints its address with %q; replace exactly that.
		msg = strings.ReplaceAll(msg, strconv.Quote(ue.URL), strconv.Quote(URL(ue.URL)))
	}
	return String(msg)
}

// URL shortens an address to scheme and host for the log. Private-tracker feed
// passkeys, indexer API keys and bot tokens travel in the query or the path,
// and logs end up pasted into bug reports.
func URL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(address hidden)"
	}
	return String(u.Scheme + "://" + u.Host + "/…")
}
