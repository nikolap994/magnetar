package dlna

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Renderer is a UPnP media renderer (a TV) that Magnetar can push a video to.
type Renderer struct {
	Name       string
	UDN        string
	IP         net.IP
	controlURL string // absolute AVTransport control URL
}

// Discover finds media renderers (TVs) on the local networks by SSDP, within
// about three seconds. Results are de-duplicated by device id.
func Discover(ctx context.Context) ([]Renderer, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()

	// Search from every real LAN interface, not one default socket: on a machine
	// with virtual adapters (WSL, Hyper-V, VPNs) a single socket often sends the
	// search out the wrong network, so the TV never hears it. TVs answer searches
	// for the AVTransport service, the renderer device, or everything.
	sts := []string{
		"urn:schemas-upnp-org:service:AVTransport:1",
		"urn:schemas-upnp-org:device:MediaRenderer:1",
		"ssdp:all",
	}
	var mu sync.Mutex
	seenLoc := map[string]bool{}
	var locs []string
	var wg sync.WaitGroup
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagMulticast == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil || !ipn.IP.IsPrivate() {
				continue
			}
			wg.Add(1)
			go func(ip net.IP) {
				defer wg.Done()
				conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip, Port: 0})
				if err != nil {
					return
				}
				defer conn.Close()
				for round := 0; round < 2; round++ { // UDP is lossy
					for _, st := range sts {
						msg := "M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: " + st + "\r\n\r\n"
						_, _ = conn.WriteToUDP([]byte(msg), ssdpAddr)
					}
				}
				_ = conn.SetReadDeadline(deadline)
				buf := make([]byte, 2048)
				for {
					n, from, err := conn.ReadFromUDP(buf)
					if err != nil {
						return
					}
					// Anything on the network can answer a search, and its LOCATION is
					// fetched next: only follow one that points at the answering device.
					if loc := headerValue(string(buf[:n]), "LOCATION"); loc != "" && atHost(loc, from.IP) {
						mu.Lock()
						if !seenLoc[loc] {
							seenLoc[loc] = true
							locs = append(locs, loc)
						}
						mu.Unlock()
					}
				}
			}(ipn.IP)
		}
	}
	wg.Wait()

	client := &http.Client{Timeout: 3 * time.Second}
	seenUDN := map[string]bool{}
	var out []Renderer
	for _, loc := range locs {
		r, err := describe(ctx, client, loc)
		if err != nil || r.controlURL == "" || seenUDN[r.UDN] {
			continue
		}
		seenUDN[r.UDN] = true
		out = append(out, r)
	}
	return out, nil
}

type xmlService struct {
	Type       string `xml:"serviceType"`
	ControlURL string `xml:"controlURL"`
}

type xmlDevice struct {
	FriendlyName string       `xml:"friendlyName"`
	UDN          string       `xml:"UDN"`
	Services     []xmlService `xml:"serviceList>service"`
	Devices      []xmlDevice  `xml:"deviceList>device"`
}

// describe fetches and parses a device description, returning the renderer with
// its AVTransport control URL resolved to an absolute address.
func describe(ctx context.Context, client *http.Client, loc string) (Renderer, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loc, nil)
	if err != nil {
		return Renderer{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Renderer{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Renderer{}, err
	}
	var root struct {
		Device xmlDevice `xml:"device"`
	}
	if err := xml.Unmarshal(body, &root); err != nil {
		return Renderer{}, err
	}
	base, _ := url.Parse(loc)
	name, udn, control := findAVTransport(root.Device)
	r := Renderer{Name: strings.TrimSpace(name), UDN: udn}
	if control != "" {
		// The TV is told to play by a POST to this address: keep it on the device.
		if cu, err := url.Parse(control); err == nil {
			if abs := base.ResolveReference(cu); abs.Hostname() == base.Hostname() {
				r.controlURL = abs.String()
			}
		}
	}
	if host, _, err := net.SplitHostPort(base.Host); err == nil {
		r.IP = net.ParseIP(host)
	}
	if r.Name == "" {
		r.Name = "TV"
	}
	return r, nil
}

// findAVTransport walks a device tree for the first AVTransport control URL,
// returning the owning device's name and id.
func findAVTransport(d xmlDevice) (name, udn, control string) {
	for _, s := range d.Services {
		if strings.Contains(s.Type, ":AVTransport:") {
			return d.FriendlyName, d.UDN, s.ControlURL
		}
	}
	for _, sub := range d.Devices {
		if n, u, c := findAVTransport(sub); c != "" {
			if n == "" {
				n = d.FriendlyName
			}
			return n, u, c
		}
	}
	return "", d.UDN, ""
}

// atHost reports whether loc is an http(s) address on the device at ip.
func atHost(loc string, ip net.IP) bool {
	u, err := url.Parse(loc)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	h := net.ParseIP(u.Hostname())
	return h != nil && h.Equal(ip)
}

func headerValue(resp, name string) string {
	for _, line := range strings.Split(resp, "\r\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), name) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// Play tells the renderer to load mediaURL and start playing it.
func (r Renderer) Play(ctx context.Context, mediaURL, title, mime string) error {
	meta := didlMetadata(mediaURL, title, mime)
	set := fmt.Sprintf(
		"<InstanceID>0</InstanceID><CurrentURI>%s</CurrentURI><CurrentURIMetaData>%s</CurrentURIMetaData>",
		xmlEscape(mediaURL), xmlEscape(meta))
	if err := r.soap(ctx, "SetAVTransportURI", set); err != nil {
		return err
	}
	return r.soap(ctx, "Play", "<InstanceID>0</InstanceID><Speed>1</Speed>")
}

// Stop tells the renderer to stop playback.
func (r Renderer) Stop(ctx context.Context) error {
	return r.soap(ctx, "Stop", "<InstanceID>0</InstanceID>")
}

func (r Renderer) soap(ctx context.Context, action, inner string) error {
	const svc = "urn:schemas-upnp-org:service:AVTransport:1"
	body := fmt.Sprintf(
		`<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:%s xmlns:u="%s">%s</u:%s></s:Body></s:Envelope>`,
		action, svc, inner, action)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.controlURL, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+svc+"#"+action+`"`)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode != http.StatusOK {
		if f := soapFault(msg); f != "" {
			return fmt.Errorf("the TV refused %s (%s)", action, f)
		}
		return fmt.Errorf("the TV refused %s (HTTP %d)", action, resp.StatusCode)
	}
	return nil
}

func didlMetadata(mediaURL, title, mime string) string {
	class := upnpClass(mime)
	// DLNA streaming flags so TVs accept a live, seekable HTTP stream.
	proto := "http-get:*:" + mime + ":DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000"
	return fmt.Sprintf(`<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/">`+
		`<item id="0" parentID="-1" restricted="1"><dc:title>%s</dc:title><upnp:class>%s</upnp:class>`+
		`<res protocolInfo="%s">%s</res></item></DIDL-Lite>`,
		xmlEscapeText(title), class, xmlEscapeText(proto), xmlEscapeText(mediaURL))
}

func soapFault(b []byte) string {
	var env struct {
		Desc string `xml:"Body>Fault>detail>UPnPError>errorDescription"`
		Code string `xml:"Body>Fault>detail>UPnPError>errorCode"`
	}
	if xml.Unmarshal(b, &env) == nil && (env.Desc != "" || env.Code != "") {
		return strings.TrimSpace(env.Desc + " " + env.Code)
	}
	return ""
}

func xmlEscapeText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// MediaURL builds a content URL for a file, reachable by a renderer at its IP.
func (s *Server) MediaURL(hash string, index int, renderer net.IP) string {
	ip := localIP(renderer)
	if ip == nil {
		return ""
	}
	return fmt.Sprintf("http://%s/dlna/media/%s/%d", net.JoinHostPort(ip.String(), strconv.Itoa(s.port)), hash, index)
}

// CastDevices discovers TVs and remembers them so a later cast can resolve the
// chosen one.
func (s *Server) CastDevices(ctx context.Context) ([]Renderer, error) {
	rs, err := Discover(ctx)
	if err != nil {
		return nil, err
	}
	s.castMu.Lock()
	s.renderers = make(map[string]Renderer, len(rs))
	for _, r := range rs {
		s.renderers[r.UDN] = r
	}
	s.castMu.Unlock()
	return rs, nil
}

// CastTo plays a torrent file on the renderer with the given id.
func (s *Server) CastTo(ctx context.Context, deviceID, hash string, index int, title string) error {
	s.castMu.Lock()
	r, ok := s.renderers[deviceID]
	s.castMu.Unlock()
	if !ok {
		return fmt.Errorf("that TV is no longer available; search again")
	}
	mediaURL := s.MediaURL(hash, index, r.IP)
	if mediaURL == "" {
		return fmt.Errorf("could not work out this computer's address on the TV's network")
	}
	mime := MediaType(title)
	if mime == "" {
		mime = "video/mpeg"
	}
	if title == "" {
		title = "Magnetar"
	}
	return r.Play(ctx, mediaURL, title, mime)
}
