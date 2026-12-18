package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"snapd-panel/internal/auth"
	"snapd-panel/internal/sensors"
	"snapd-panel/internal/snapd"
	"snapd-panel/web"
)

const cookieName = "__Host-snapd-panel"

type plan struct {
	session string
	req     snapd.Request
	until   time.Time
}

type server struct {
	host    string
	lan     netip.Prefix
	auth    *auth.Manager
	call    func(context.Context, snapd.Request) ([]byte, error)
	mu      sync.Mutex
	writing bool
	plans   map[string]plan
	slots   chan struct{}
}

func newServer(host string, lan netip.Prefix, file string) *server {
	d := &server{host: host, lan: lan, plans: make(map[string]plan), call: snapd.Run, slots: make(chan struct{}, 5)}
	d.auth = auth.New(file, func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		clear(d.plans)
	})
	return d
}

// Serve runs the HTTPS console on the configured LAN address.
func Serve(host string, lan netip.Prefix) error {
	l, err := net.Listen("tcp4", host)
	if err != nil {
		return err
	}
	d := newServer(host, lan, auth.AccountPath)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sensors.Start(ctx)
	s := http.Server{
		Handler:           d.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      65 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16384,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return s.ServeTLS(l, "/etc/snapd-panel/server.crt", "/etc/snapd-panel/key.pem")
}

func (d *server) api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fail := func(status int, msg string) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "https://"+d.host || r.Header.Get("Content-Type") != "application/json" {
		fail(403, "Invalid request origin or content type.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	cookie := &http.Cookie{Name: cookieName, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
	if r.URL.Path == "/login" {
		var body struct{ Username, Password string }
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || dec.Decode(&struct{}{}) != io.EOF || body.Username == "" || body.Password == "" || len(body.Password) > 512 {
			fail(400, "Enter your username and password.")
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		token, status := d.auth.Login(ip, body.Username, body.Password)
		if status == 503 {
			fail(status, "Set the admin password on the device first.")
			return
		}
		if status == 429 {
			fail(status, "Too many attempts. Try again in a minute.")
			return
		}
		if status != 200 {
			fail(status, "Incorrect username or password.")
			return
		}
		cookie.Value = token
		cookie.MaxAge = int(auth.Lifetime.Seconds())
		http.SetCookie(w, cookie)
		fmt.Fprint(w, "{}")
		return
	}
	session := ""
	if c, err := r.Cookie(cookieName); err == nil {
		session = c.Value
	}
	active, configured := d.auth.Session(session, r.URL.Path == "/logout")
	if r.URL.Path == "/logout" {
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		fmt.Fprint(w, "{}")
		return
	}
	if r.URL.Path == "/session" {
		json.NewEncoder(w).Encode(map[string]bool{"active": active, "configured": configured})
		return
	}
	if !active {
		fail(401, "Session expired. Sign in again.")
		return
	}
	var x snapd.Request
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&x) != nil || dec.Decode(&struct{}{}) != io.EOF {
		fail(400, "Invalid request format.")
		return
	}
	switch x.Op {
	case "plan":
		if !x.ValidAction() {
			fail(400, "Invalid action.")
			return
		}
		id := auth.NewToken()
		d.mu.Lock()
		for k, p := range d.plans {
			if time.Now().After(p.until) {
				delete(d.plans, k)
			}
		}
		if len(d.plans) >= 30 {
			d.mu.Unlock()
			fail(429, "Please try again later.")
			return
		}
		d.plans[id] = plan{session, x, time.Now().Add(2 * time.Minute)}
		d.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"ticket": id}})
		return
	case "confirm":
		d.mu.Lock()
		p, ok := d.plans[x.Ticket]
		if p.session == session {
			delete(d.plans, x.Ticket)
		}
		if !ok || p.session != session || time.Now().After(p.until) || d.writing {
			d.mu.Unlock()
			fail(409, "Confirmation expired or another change is in progress. Refresh and try again.")
			return
		}
		d.writing = true
		d.mu.Unlock()
		defer func() { d.mu.Lock(); d.writing = false; d.mu.Unlock() }()
		x = p.req
		x.Op = "apply"
	case "search":
		if strings.TrimSpace(x.Q) == "" || len(x.Q) > 210 {
			fail(400, "Invalid search term.")
			return
		}
	case "detail", "access":
		if !snapd.ValidName(x.Name) {
			fail(400, "Invalid snap name.")
			return
		}
	case "sensors":
		json.NewEncoder(w).Encode(map[string]any{"data": sensors.Snapshot()})
		return
	case "overview", "updates", "featured":
	default:
		fail(400, "Unsupported action.")
		return
	}
	select {
	case d.slots <- struct{}{}:
		defer func() { <-d.slots }()
	default:
		fail(429, "Too many requests. Try again later.")
		return
	}
	parent := r.Context()
	if x.Op == "apply" {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 55*time.Second)
	defer cancel()
	out, e := d.call(ctx, x)
	if e != nil {
		fail(502, e.Error())
		return
	}
	w.Write(out)
}

func (d *server) handler() http.Handler {
	mux := http.NewServeMux()
	for _, path := range []string{"/api", "/login", "/logout", "/session"} {
		mux.HandleFunc(path, d.api)
	}
	mux.Handle("/", http.FileServerFS(web.Assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		addr, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil || !d.lan.Contains(addr.Addr()) || r.TLS == nil || r.Host != d.host {
			http.Error(w, "Invalid Host", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
