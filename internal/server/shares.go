package server

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	shareTTL       = 24 * time.Hour
	maxActiveShare = 128
)

type sharedFile struct {
	hash      string
	index     int
	expiresAt time.Time
}

type shareStore struct {
	mu    sync.Mutex
	items map[string]sharedFile
}

func newShareStore() *shareStore {
	return &shareStore{items: make(map[string]sharedFile)}
}

func (s *shareStore) add(hash string, index int, now time.Time) (string, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, item := range s.items {
		if !now.Before(item.expiresAt) {
			delete(s.items, token)
		}
	}
	if len(s.items) >= maxActiveShare {
		return "", time.Time{}, errors.New("too many active file shares; revoke an existing link and try again")
	}
	for range 3 {
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return "", time.Time{}, fmt.Errorf("create share token: %w", err)
		}
		token := hex.EncodeToString(raw)
		if _, exists := s.items[token]; exists {
			continue
		}
		expiresAt := now.Add(shareTTL)
		s.items[token] = sharedFile{hash: hash, index: index, expiresAt: expiresAt}
		return token, expiresAt, nil
	}
	return "", time.Time{}, errors.New("could not create a unique share token")
}

func (s *shareStore) get(token string, now time.Time) (sharedFile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[token]
	if ok && !now.Before(item.expiresAt) {
		delete(s.items, token)
		return sharedFile{}, false
	}
	return item, ok
}

func (s *shareStore) delete(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[token]; !ok {
		return false
	}
	delete(s.items, token)
	return true
}

func validShareToken(token string) bool {
	if len(token) != 64 {
		return false
	}
	_, err := hex.DecodeString(token)
	return err == nil
}

func (s *Server) handleCreateShare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Hash  string `json:"hash"`
		Index int    `json:"index"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if req.Index < 0 {
		writeErr(w, http.StatusBadRequest, errors.New("invalid file index"))
		return
	}
	rs := s.remoteStatus()
	if !rs.Enabled {
		writeErr(w, http.StatusConflict, errors.New("enable local network access in Settings → Web interface before sharing files"))
		return
	}
	if rs.RestartRequired {
		writeErr(w, http.StatusConflict, errors.New("restart Magnetar to apply the local network settings before sharing files"))
		return
	}
	if len(rs.URLs) == 0 {
		writeErr(w, http.StatusServiceUnavailable, errors.New("no private network address is available for file sharing"))
		return
	}
	if s.eng == nil {
		writeErr(w, http.StatusServiceUnavailable, errors.New("file sharing is not available in this mode"))
		return
	}
	filePath, complete, err := s.eng.FilePath(req.Hash, req.Index)
	if err != nil {
		writeErr(w, fileStatus(err), err)
		return
	}
	if !complete {
		writeErr(w, http.StatusConflict, errors.New("only fully downloaded files can be shared"))
		return
	}
	info, err := os.Stat(filePath)
	if err != nil {
		writeErr(w, http.StatusNotFound, errors.New("downloaded file is no longer available"))
		return
	}
	if !info.Mode().IsRegular() {
		writeErr(w, http.StatusBadRequest, errors.New("only regular files can be shared"))
		return
	}
	token, expiresAt, err := s.shares.add(req.Hash, req.Index, time.Now())
	if err != nil {
		writeErr(w, http.StatusTooManyRequests, err)
		return
	}
	urls := make([]string, 0, len(rs.URLs))
	for _, u := range rs.URLs {
		urls = append(urls, strings.TrimRight(u.URL, "/")+"/share/"+token)
	}
	writeJSON(w, map[string]any{
		"token":     token,
		"name":      filepath.Base(filePath),
		"urls":      urls,
		"expiresAt": expiresAt,
	})
}

func (s *Server) handleRevokeShare(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if !validShareToken(token) || !s.shares.delete(token) {
		writeErr(w, http.StatusNotFound, errors.New("share link not found"))
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func privateLANClient(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return false
	}
	host, _, _ = strings.Cut(host, "%")
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsPrivate() {
		return false
	}
	ifs, err := net.Interfaces()
	if err != nil {
		return false
	}
	var subnets []*net.IPNet
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if subnet, ok := addr.(*net.IPNet); ok && subnet.IP.IsPrivate() {
				subnets = append(subnets, subnet)
			}
		}
	}
	return privateLANContains(ip, subnets)
}

func privateLANContains(ip net.IP, subnets []*net.IPNet) bool {
	if ip == nil || !ip.IsPrivate() {
		return false
	}
	for _, subnet := range subnets {
		if subnet.Contains(ip) {
			return true
		}
	}
	return false
}

func (s *Server) handleSharedDownload(w http.ResponseWriter, r *http.Request) {
	if !privateLANClient(r.RemoteAddr) {
		writeErr(w, http.StatusForbidden, errors.New("file shares are available only from the same private network"))
		return
	}
	token := r.PathValue("token")
	if !validShareToken(token) {
		http.NotFound(w, r)
		return
	}
	share, ok := s.shares.get(token, time.Now())
	if !ok {
		http.NotFound(w, r)
		return
	}
	filePath, complete, err := s.eng.FilePath(share.hash, share.index)
	if err != nil || !complete {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	name := filepath.Base(filePath)
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": name})
	if disposition == "" {
		disposition = "attachment"
	}
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Disposition", disposition)
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	http.ServeContent(w, r, name, info.ModTime(), file)
}
