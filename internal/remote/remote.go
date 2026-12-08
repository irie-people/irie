// Package remote is the phone app's gateway (docs/PHONE.md). `irie remote
// serve` serves the app over HTTPS on the machine's local network, and
// relays the core's ops between the phones paired with this machine and
// the core's socket. It is a client of the socket like any other
// (docs/CORE.md): it keeps no rules of its own, and lets a phone use only
// the ops in Ops. A setup page on the same port, over plain HTTP, hands out
// the profile that makes a phone trust Irie's certificate authority.
package remote

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/remote/web"
)

// Web is the phone app's files.
func Web() fs.FS { return web.FS }

// Ops are the ops a phone may send: what a person does from the phone app.
// Left out are those that act on the machine's own screen (show, flip), on
// Irie's setup (config, theme, tool, local, preflight, move, trod) or that
// only agents send (hook, status).
var Ops = []string{
	ipc.OpHello, ipc.OpList, ipc.OpInput, ipc.OpComplete, ipc.OpConversation, ipc.OpSend,
	ipc.OpPark, ipc.OpUnpark, ipc.OpClose, ipc.OpReopen, ipc.OpUndo, ipc.OpRedo, ipc.OpRename,
	ipc.OpPriority, ipc.OpFreeze, ipc.OpThaw, ipc.OpRate, ipc.OpResult, ipc.OpRoute, ipc.OpDog,
	ipc.OpReorder, ipc.OpScreen, ipc.OpKeys, ipc.OpZen,
}

// Features are the features of hello, besides Ops, that a phone may use:
// the live terminal of the app's Term view.
var Features = []string{ipc.FeatureScreenLive}

// Options configure the gateway.
type Options struct {
	Socket  string // the core's socket
	Dir     string // where the authority, the devices and the pairing code live
	Listen  string // the address to listen on; "" = every address
	Port    int    // the app over HTTPS, and its setup page over plain HTTP
	Name    string // what the phone calls this machine
	Version string
	Log     *slog.Logger
	// Panes are the web panes phones reach (remote.panes, §2.2 of
	// docs/PHONE.md): a pane's id, such as invoices.invoices, and its port.
	Panes map[string]int
	// Web is the app's files; nil serves the ones built in. A preview
	// (tools/phonepreview) serves a checkout's, read afresh on each load.
	Web fs.FS
}

// Server is the gateway.
type Server struct {
	opt    Options
	id     string
	store  *Store
	ca     *Authority
	leaves *Leaves
	web    fs.FS
	log    *slog.Logger
	pusher *pusher
	panes  *paneBook
}

// New prepares a gateway: its authority, made on first use, and its
// machine id.
func New(opt Options) (*Server, error) {
	ca, err := LoadAuthority(opt.Dir)
	if err != nil {
		return nil, fmt.Errorf("the certificate authority: %w", err)
	}
	id, err := MachineID(opt.Dir)
	if err != nil {
		return nil, err
	}
	if opt.Name == "" {
		opt.Name = MachineName()
	}
	log := opt.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	files := opt.Web
	if files == nil {
		files = Web()
	}
	return &Server{
		opt: opt, id: id, store: &Store{Dir: opt.Dir}, ca: ca,
		leaves: &Leaves{CA: ca, Names: LocalNames, Addrs: Addrs},
		web:    files, log: log, pusher: newPusher(log),
		panes: &paneBook{ask: func() (ipc.PluginsResult, error) {
			var res ipc.PluginsResult
			err := ipc.Call(opt.Socket, 3*time.Second, ipc.OpPlugins, ipc.PluginsArgs{}, &res)
			return res, err
		}},
	}, nil
}

// AppTLS is the TLS of the app's port: a certificate from leaves for the
// address the client dialed, TLS 1.3 and nothing older, and Go's own choice
// of key exchange. TLS 1.3 sends the certificates sealed (RFC 8446 §2),
// where TLS 1.2 showed the network the machine's name, its addresses and
// the authority's name; it is also the only version with a post-quantum key
// exchange, and every client has it: Go's, and Apple's since iOS 12.2. Go's
// choice of key exchange puts the hybrid post-quantum X25519MLKEM768 first,
// so what a phone or a peer sends today can't be read later by a quantum
// computer that breaks X25519, and still lets a client without it in on
// X25519. Naming CurvePreferences here would drop that default, and so
// would a go line below 1.24 in go.mod (GODEBUG tlsmlkem); the peer
// package's tests check both ends agree on it.
func AppTLS(leaves *Leaves) *tls.Config {
	return &tls.Config{GetCertificate: leaves.GetCertificate, MinVersion: tls.VersionTLS13}
}

// Agreed says what a connection settled on, for the log and the list of
// phones: the TLS version and the key exchange, as "TLS 1.3,
// X25519MLKEM768". A key exchange that is not a post-quantum hybrid says
// so, since what such a connection carries could be read later by whoever
// recorded it and gets a quantum computer: a phone from before iOS 26 has
// no other. It leaves out what one device's connections may differ in, such
// as the protocol, so that it changes only when the privacy of the link
// does. It is "" without TLS.
func Agreed(cs *tls.ConnectionState) string {
	if cs == nil {
		return ""
	}
	kex := cs.CurveID.String()
	if !strings.Contains(kex, "MLKEM") {
		kex += notPostQuantum
	}
	return tls.VersionName(cs.Version) + ", " + kex
}

// notPostQuantum ends what Agreed says of a connection whose key exchange
// is not a post-quantum hybrid.
const notPostQuantum = " (not post-quantum)"

// Run serves until ctx ends: on the one port, the app over HTTPS and the
// setup page over plain HTTP, told apart by each connection's first byte;
// and each of remote.panes over HTTPS on its own. A pane's port that can't
// be had is left out, with a warning in the log: the app goes on without
// it.
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", net.JoinHostPort(s.opt.Listen, strconv.Itoa(s.opt.Port)))
	if err != nil {
		return err
	}
	tlsLn, setupLn := split(ln, 10*time.Second)
	app := &http.Server{
		Handler:           s.App(),
		TLSConfig:         AppTLS(s.leaves),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          log.New(newHandshakeLog(s.log), "", 0),
	}
	setup := &http.Server{
		Handler:           s.Setup(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelDebug),
	}
	errs := make(chan error, 2)
	go func() { errs <- app.ServeTLS(tlsLn, "", "") }()
	go func() { errs <- setup.Serve(setupLn) }()
	go s.notify(ctx)
	s.log.Info("serving", "at", ln.Addr().String(), "name", s.opt.Name)
	var panes []*http.Server
	for _, id := range slices.Sorted(maps.Keys(s.opt.Panes)) {
		ln, err := net.Listen("tcp", net.JoinHostPort(s.opt.Listen, strconv.Itoa(s.opt.Panes[id])))
		if err != nil {
			s.log.Warn("pane: listen", "pane", id, "err", err)
			continue
		}
		srv := &http.Server{
			Handler:           s.Pane(id),
			TLSConfig:         AppTLS(s.leaves),
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       2 * time.Minute,
			ErrorLog:          log.New(newHandshakeLog(s.log.With("pane", id)), "", 0),
		}
		panes = append(panes, srv)
		go func() {
			if err := srv.ServeTLS(ln, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
				s.log.Warn("pane: serve", "pane", id, "err", err)
			}
		}()
		s.log.Info("serving pane", "pane", id, "at", ln.Addr().String())
	}
	select {
	case <-ctx.Done():
		err = nil
	case err = <-errs:
	}
	shut, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	app.Shutdown(shut)
	setup.Shutdown(shut)
	for _, p := range panes {
		p.Shutdown(shut)
	}
	return err
}

// csp keeps the app to its own files. It talks to other machines' gateways
// over https, and to nothing else.
const csp = "default-src 'self'; connect-src 'self' https:; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; " +
	"manifest-src 'self'; worker-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

// App is the HTTPS side: the app's files and its API.
func (s *Server) App() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/info", s.info)
	mux.HandleFunc("POST /api/pair", s.pair)
	mux.HandleFunc("POST /api/call", s.authed(s.call))
	mux.HandleFunc("POST /api/subscribe", s.authed(s.subscribe))
	mux.HandleFunc("DELETE /api/device", s.authed(s.forgetMe))
	mux.HandleFunc("POST /api/push", s.authed(s.push))
	mux.HandleFunc("DELETE /api/push", s.authed(s.push))
	mux.HandleFunc("OPTIONS /api/", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": ipc.Errorf(ipc.CodeNotFound, "no such call")})
	})
	mux.HandleFunc("GET /"+brand.Slug+".mobileconfig", s.profile)
	mux.Handle("GET /", s.files("index.html"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localPeer(r.RemoteAddr) {
			s.refuse(w, r)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			// The app on one machine talks to the others' gateways, so
			// a page served from a local name or address may ask; a
			// page on the internet may not. A token, never a cookie,
			// carries who is asking.
			if o := r.Header.Get("Origin"); o != "" && localOrigin(o) {
				h.Set("Access-Control-Allow-Origin", o)
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				h.Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
				h.Set("Access-Control-Max-Age", "600")
				h.Add("Vary", "Origin")
			}
			h.Set("Cache-Control", "no-store")
			// A POST must say it is JSON, which no page can send to
			// another origin without asking first: so no page elsewhere
			// can spend a pairing code's tries.
			if r.Method == http.MethodPost && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				writeJSON(w, http.StatusUnsupportedMediaType, map[string]any{"error": ipc.Errorf(ipc.CodeBadRequest, "send JSON, with Content-Type: application/json")})
				return
			}
		} else {
			h.Set("Content-Security-Policy", csp)
			if r.URL.Path == "/" {
				// The app opening: once per launch of the app.
				s.log.Info("app", "from", r.RemoteAddr, "agent", r.UserAgent())
			}
		}
		mux.ServeHTTP(w, r)
	})
}

// Setup is the plain HTTP side of the port: only the setup page and the
// profile, which a phone needs before it can trust the HTTPS side. No API
// is served here.
func (s *Server) Setup() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /setup.json", func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(r.Host); err == nil {
			host = h
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"name":        s.opt.Name,
			"https":       "https://" + net.JoinHostPort(host, strconv.Itoa(s.opt.Port)) + "/",
			"profile":     "/" + brand.Slug + ".mobileconfig",
			"fingerprint": s.ca.Fingerprint(),
		})
	})
	mux.HandleFunc("GET /"+brand.Slug+".mobileconfig", s.profile)
	mux.HandleFunc("GET /"+brand.Slug+"-ca.cer", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Write(s.ca.Cert.Raw)
	})
	// Only the setup page's own files: the app itself, and its token,
	// belong on the HTTPS side.
	files := s.files("setup.html")
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(path.Clean(r.URL.Path), "/") {
		case "", "setup.html", "setup.js", "icon-180.png", "icon-192.png", "icon-512.png", "favicon.ico":
			files.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localPeer(r.RemoteAddr) {
			s.refuse(w, r)
			return
		}
		// Few requests come here, and each is a step of a phone's setup,
		// which the log then shows.
		s.log.Info("setup", "path", r.URL.Path, "from", r.RemoteAddr, "agent", r.UserAgent())
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", csp)
		mux.ServeHTTP(w, r)
	})
}

// localOrigin says whether a page's origin is on a local name or address,
// as every gateway's own pages are.
func localOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	h := u.Hostname()
	if ip := net.ParseIP(h); ip != nil {
		return localIP(ip) || slices.ContainsFunc(links(), func(n *net.IPNet) bool { return n.Contains(ip) })
	}
	return localName(h)
}

// refuse turns away a request from beyond the machine's local networks.
func (s *Server) refuse(w http.ResponseWriter, r *http.Request) {
	s.log.Warn("refused", "from", r.RemoteAddr, "path", r.URL.Path)
	http.Error(w, brand.Name+" answers only on its machine's local network.", http.StatusForbidden)
}

// localPeer says whether a request comes from the machine's own networks:
// from an address the authority could name (private, shared, link-local
// or loopback), or from one on the same link as an address of this
// machine's, as a phone's global IPv6 address on the home network is.
func localPeer(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	host, _, _ = strings.Cut(host, "%") // a link-local address's zone
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if localIP(ip) {
		return true
	}
	return slices.ContainsFunc(links(), func(n *net.IPNet) bool { return n.Contains(ip) })
}

var (
	linksMu   sync.Mutex
	linksAt   time.Time
	linksSeen []*net.IPNet
)

// links are the networks this machine's interfaces are on, as their
// addresses and masks say, read again every 10 s. A mask too short to be
// one link, as a tunnel's may be, is left out.
func links() []*net.IPNet {
	linksMu.Lock()
	defer linksMu.Unlock()
	if time.Since(linksAt) < 10*time.Second {
		return linksSeen
	}
	linksAt, linksSeen = time.Now(), nil
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ones, bits := n.Mask.Size()
			if bits == 32 && ones >= 16 || bits == 128 && ones >= 48 {
				linksSeen = append(linksSeen, &net.IPNet{IP: n.IP.Mask(n.Mask), Mask: n.Mask})
			}
		}
	}
	return linksSeen
}

// files serves the app's files, with index for "/". Every file is checked
// for a newer version on each load; the service worker keeps them for when
// the machine can't be reached.
func (s *Server) files(index string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		switch name {
		case "":
			name = index
		case "favicon.ico":
			name = "icon-192.png"
		}
		data, err := fs.ReadFile(s.web, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		switch path.Ext(name) {
		case ".html":
			h.Set("Content-Type", "text/html; charset=utf-8")
		case ".js":
			h.Set("Content-Type", "text/javascript; charset=utf-8")
		case ".css":
			h.Set("Content-Type", "text/css; charset=utf-8")
		case ".webmanifest":
			h.Set("Content-Type", "application/manifest+json")
		case ".json":
			h.Set("Content-Type", "application/json")
		case ".png":
			h.Set("Content-Type", "image/png")
		case ".svg":
			h.Set("Content-Type", "image/svg+xml")
		}
		h.Set("Cache-Control", "no-cache")
		switch path.Ext(name) {
		case ".html", ".js", ".css", ".webmanifest", ".json":
			data = []byte(brand.Text(string(data)))
		}
		w.Write(data)
	})
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="`+brand.Name+`.mobileconfig"`)
	w.Write(s.ca.Profile())
}

// Info is what any phone may know of this machine before it pairs.
type Info struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	API     int    `json:"api"`
	OS      string `json:"os"`
	Push    bool   `json:"push"` // it sends notifications
}

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Info{ID: s.id, Name: s.opt.Name, Version: s.opt.Version, API: ipc.API, OS: runtime.GOOS, Push: true})
}

func (s *Server) pair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code   string `json:"code"`
		Device string `json:"device"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": ipc.Errorf(ipc.CodeBadRequest, "send the code as JSON")})
		return
	}
	token, d, err := s.store.Pair(req.Code, req.Device)
	var pe *PairError
	switch {
	case errors.As(err, &pe):
		status := http.StatusForbidden
		if pe == ErrTooMany {
			status = http.StatusTooManyRequests
		}
		s.log.Warn("pair refused", "from", r.RemoteAddr, "why", pe.Code)
		writeJSON(w, status, map[string]any{"error": pe})
		return
	case err != nil:
		s.log.Error("pair", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": ipc.Errorf(ipc.CodeInternal, "%v", err)})
		return
	}
	s.log.Info("paired", "device", d.ID, "name", d.Name, "from", r.RemoteAddr)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "device": d.ID, "machine": map[string]string{"id": s.id, "name": s.opt.Name}})
}

// authed lets through only a request from a paired phone.
func (s *Server) authed(h func(http.ResponseWriter, *http.Request, Device)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		d, err := s.store.Device(strings.TrimSpace(token))
		var pe *PairError
		if errors.As(err, &pe) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": pe})
			return
		}
		if err != nil {
			s.log.Error("devices", "err", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": ipc.Errorf(ipc.CodeInternal, "%v", err)})
			return
		}
		// What each phone's and peer's connection agreed goes in the log
		// when it is first known and when it changes, and
		// `irie remote devices` shows the last.
		if agreed := Agreed(r.TLS); s.store.Saw(d, agreed) {
			s.log.Info("link", "device", d.ID, "agreed", agreed)
		}
		h(w, r, d)
	}
}

func (s *Server) forgetMe(w http.ResponseWriter, r *http.Request, d Device) {
	if _, err := s.store.Forget(d.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": ipc.Errorf(ipc.CodeInternal, "%v", err)})
		return
	}
	s.log.Info("forgot", "device", d.ID, "name", d.Name)
	w.WriteHeader(http.StatusNoContent)
}

// coreDown is what a phone hears when the core does not answer, as for the
// few seconds an install restarts it.
func (s *Server) coreDown(err error) *ipc.Error {
	s.log.Warn("core", "err", err)
	return &ipc.Error{Code: "core_down", Msg: fmt.Sprintf(brand.Name+" isn't answering on %s just now; it restarts on its own within a few seconds.", s.opt.Name)}
}

// call relays one op to the core and its reply back, as the core wrote it.
func (s *Server) call(w http.ResponseWriter, r *http.Request, d Device) {
	var req struct {
		Op   string          `json:"op"`
		Args json.RawMessage `json:"args"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": ipc.Errorf(ipc.CodeBadRequest, "send {op, args} as JSON")})
		return
	}
	if !slices.Contains(Ops, req.Op) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": ipc.Errorf(ipc.CodeUnknownOp, "the phone app can't %s", req.Op)})
		return
	}
	if len(req.Args) == 0 || string(req.Args) == "null" {
		req.Args = json.RawMessage(`{}`)
	}
	c, err := ipc.Dial(s.opt.Socket, 2*time.Second)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": s.coreDown(err)})
		return
	}
	defer c.Close()
	c.Timeout = 2 * time.Minute
	var res json.RawMessage
	err = c.Call(req.Op, req.Args, &res)
	var e *ipc.Error
	switch {
	case errors.As(err, &e):
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": e})
		return
	case err != nil:
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": s.coreDown(err)})
		return
	}
	switch req.Op {
	case ipc.OpHello:
		res = s.hello(res)
	case ipc.OpList:
		res = hideInList(res)
	}
	if len(res) == 0 {
		res = json.RawMessage(`{}`)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
}

// hello names only the features a phone may use, so it offers no more.
func (s *Server) hello(raw json.RawMessage) json.RawMessage {
	var h ipc.HelloResult
	if json.Unmarshal(raw, &h) != nil {
		return raw
	}
	h.Features = slices.DeleteFunc(h.Features, func(f string) bool { return !slices.Contains(Ops, f) && !slices.Contains(Features, f) })
	b, err := json.Marshal(h)
	if err != nil {
		return raw
	}
	return b
}

// pingEvery keeps a phone's stream from looking dead while nothing
// changes, and is how soon a forgotten phone's stream ends. Tests shorten
// it.
var pingEvery = 15 * time.Second

// subscribe relays a subscription: the core's reply as the first line,
// then its frames as it writes them, and a ping when it is quiet.
func (s *Server) subscribe(w http.ResponseWriter, r *http.Request, d Device) {
	var args struct {
		Session      string `json:"session,omitempty"`
		Agent        string `json:"agent,omitempty"`
		Conversation bool   `json:"conversation,omitempty"`
		Screen       bool   `json:"screen,omitempty"`
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &args); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": ipc.Errorf(ipc.CodeBadRequest, "send the subscription's args as JSON")})
			return
		}
	}
	h := w.Header()
	h.Set("Content-Type", "application/x-ndjson")
	h.Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)
	line := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return s.writeLine(w, rc, b)
	}

	conn, err := net.DialTimeout("unix", s.opt.Socket, 2*time.Second)
	if err != nil {
		line(map[string]any{"ok": false, "error": s.coreDown(err)})
		return
	}
	defer conn.Close()
	req, _ := json.Marshal(map[string]any{"id": 1, "op": ipc.OpSubscribe, "args": args})
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := conn.Write(append(req, '\n')); err != nil {
		line(map[string]any{"ok": false, "error": s.coreDown(err)})
		return
	}
	rd := bufio.NewReaderSize(conn, 64<<10)
	first, err := readLine(rd)
	if err != nil {
		line(map[string]any{"ok": false, "error": s.coreDown(err)})
		return
	}
	var rep ipc.Reply
	if err := json.Unmarshal(first, &rep); err != nil || !rep.OK {
		if rep.Error == nil {
			rep.Error = s.coreDown(fmt.Errorf("subscribe: %s", first))
		}
		line(map[string]any{"ok": false, "error": rep.Error})
		return
	}
	conn.SetDeadline(time.Time{})
	if line(map[string]any{"ok": true}) != nil {
		return
	}

	frames := make(chan []byte, 16)
	go func() {
		defer close(frames)
		for {
			f, err := readLine(rd)
			if err != nil {
				return
			}
			select {
			case frames <- f:
			case <-r.Context().Done():
				return
			}
		}
	}()
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		select {
		case f, ok := <-frames:
			if !ok {
				return
			}
			if f = hidePeers(f); f != nil && s.writeLine(w, rc, f) != nil {
				return
			}
		case <-ping.C:
			// A phone forgotten meanwhile hears no more.
			if !s.store.Paired(d.ID) || s.writeLine(w, rc, []byte(`{"t":"ping"}`)) != nil {
				return
			}
		case <-r.Context().Done():
			return
		}
	}
}

// writeLine writes one line of a stream and flushes it, giving up on a
// phone that has not taken it in 30 s.
func (s *Server) writeLine(w http.ResponseWriter, rc *http.ResponseController, b []byte) error {
	rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
	if _, err := w.Write(append(b[:len(b):len(b)], '\n')); err != nil {
		return err
	}
	return rc.Flush()
}

// readLine reads one line of the core's socket, up to ipc.MaxMessage.
func readLine(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		chunk, err := r.ReadSlice('\n')
		line = append(line, chunk...)
		switch {
		case err == nil:
			return line[:len(line)-1], nil
		case err != bufio.ErrBufferFull:
			return nil, err
		case len(line) > ipc.MaxMessage:
			return nil, errors.New("the core sent a line too long")
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// MachineName is what a phone calls this machine when remote.name is
// empty: on macOS its computer name, as Sharing settings show it, else its
// host name without a .local.
func MachineName() string {
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("scutil", "--get", "ComputerName").Output(); err == nil {
			if n := strings.TrimSpace(string(out)); n != "" {
				return n
			}
		}
	}
	h, _ := os.Hostname()
	h = strings.TrimSuffix(h, ".local")
	if h == "" {
		h = "this machine"
	}
	return h
}

var (
	namesOnce sync.Once
	names     []string
)

// LocalNames are the names a phone may reach this machine by: its
// Bonjour name, name.local, as macOS's local host name or Avahi's host name
// give it.
func LocalNames() []string {
	namesOnce.Do(func() {
		var hs []string
		if runtime.GOOS == "darwin" {
			if out, err := exec.Command("scutil", "--get", "LocalHostName").Output(); err == nil {
				hs = append(hs, strings.TrimSpace(string(out)))
			}
		}
		if h, err := os.Hostname(); err == nil {
			hs = append(hs, h)
		}
		for _, h := range hs {
			h = strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(h, "."), ".local"))
			if h != "" && !strings.Contains(h, ".") && !slices.Contains(names, h+".local") {
				names = append(names, h+".local")
			}
		}
	})
	return names
}

// Addrs are this machine's addresses on the networks it is up on.
func Addrs() []net.IP {
	var out []net.IP
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 {
			continue
		}
		as, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok {
				out = append(out, n.IP)
			}
		}
	}
	return out
}

// LANAddr is this machine's address on its local network: an IPv4
// address of a network interface that can broadcast, as Wi-Fi and Ethernet
// can, and is not a VPN's tunnel or a container's bridge. A VPN such as
// Mullvad also gives a private address, which no phone can reach.
func LANAddr() net.IP {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	virtual := []string{"docker", "br-", "veth", "virbr", "bridge", "utun", "wg", "tun", "tap", "awdl", "llw", "anpi", "vmnet", "vboxnet", "lxc", "cni", "flannel", "tailscale", "zt"}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 || i.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 ||
			slices.ContainsFunc(virtual, func(p string) bool { return strings.HasPrefix(i.Name, p) }) {
			continue
		}
		as, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok {
				if ip4 := n.IP.To4(); ip4 != nil && localIP(ip4) && !ip4.IsLinkLocalUnicast() {
					return ip4
				}
			}
		}
	}
	return nil
}
