package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed web/*.html web/*.svg web/*.css web/*.js
var assets embed.FS

const cookieName = "__Host-snapd-panel"
const lifetime = 7 * 24 * time.Hour

type Request struct {
	Op      string `json:"op"`
	Name    string `json:"name"`
	Q       string `json:"q"`
	Action  string `json:"action"`
	Rev     string `json:"rev"`
	Channel string `json:"channel"`
	Service string `json:"service"`
	Ticket  string `json:"ticket"`
}
type Plan struct {
	session string
	req     Request
	until   time.Time
}
type Runner func(context.Context, Request) ([]byte, error)
type Desk struct {
	host, file string
	lan        netip.Prefix
	loginMu    sync.Mutex
	account    *account
	version    [32]byte
	sessions   map[string]time.Time
	failures   map[string]attempt
	call       Runner
	mu         sync.Mutex
	writing    bool
	plans      map[string]Plan
	slots      chan struct{}
}

func random() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}

var packageName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var revision = regexp.MustCompile(`^[0-9]{1,12}$`)
var serviceName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$`)
var track = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,50}/stable$`)

func validAction(x Request) bool {
	if !packageName.MatchString(x.Name) || len(x.Name) > 40 || !revision.MatchString(x.Rev) {
		return false
	}
	switch x.Action {
	case "install":
		return track.MatchString(x.Channel)
	case "refresh", "remove", "revert":
		return true
	case "start", "stop", "restart":
		return serviceName.MatchString(x.Service)
	}
	return false
}
func local(ctx context.Context, x Request) ([]byte, error) {
	arg, _ := json.Marshal(x)
	arg = append(arg, 10)
	var out []byte
	var err error
	if x.Op == "apply" {
		c, e := (&net.Dialer{}).DialContext(ctx, "unix", "/run/snapd-panel-write.sock")
		if e != nil {
			return nil, fmt.Errorf("Could not reach the local change service.")
		}
		defer c.Close()
		deadline, _ := ctx.Deadline()
		c.SetDeadline(deadline)
		if _, err = c.Write(arg); err == nil {
			out, err = io.ReadAll(io.LimitReader(c, 65536))
		}
	} else {
		return response(daemon.query(ctx, x)), nil
	}
	if err != nil || !json.Valid(out) {
		return nil, fmt.Errorf("No valid response from the change service. Check the activity log.")
	}
	return out, nil
}

type attempt struct {
	count int
	until time.Time
}

func (d *Desk) api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fail := func(status int, msg string) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "https://"+d.host || r.Header.Get("Content-Type") != "application/json" {
		fail(403, "Invalid request origin or content type.")
		return
	}
	d.reload()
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
		token, status := d.login(ip, body.Username, body.Password)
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
		cookie.MaxAge = int(lifetime.Seconds())
		http.SetCookie(w, cookie)
		fmt.Fprint(w, "{}")
		return
	}
	session := ""
	if c, err := r.Cookie(cookieName); err == nil {
		session = c.Value
	}
	d.mu.Lock()
	configured := d.account != nil
	active := time.Now().Before(d.sessions[session])
	if !active || r.URL.Path == "/logout" {
		delete(d.sessions, session)
	}
	d.mu.Unlock()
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
	var x Request
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&x) != nil || dec.Decode(&struct{}{}) != io.EOF {
		fail(400, "Invalid request format.")
		return
	}
	switch x.Op {
	case "plan":
		if !validAction(x) {
			fail(400, "Invalid action.")
			return
		}
		id := random()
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
		d.plans[id] = Plan{session, x, time.Now().Add(2 * time.Minute)}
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
		if !packageName.MatchString(x.Name) || len(x.Name) > 40 {
			fail(400, "Invalid snap name.")
			return
		}
	case "sensors":
		json.NewEncoder(w).Encode(object{"data": sensors.snapshot()})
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
func (d *Desk) handler() http.Handler {
	sub, _ := fs.Sub(assets, "web")
	mux := http.NewServeMux()
	for _, path := range []string{"/api", "/login", "/logout", "/session"} {
		mux.HandleFunc(path, d.api)
	}
	mux.Handle("/", http.FileServerFS(sub))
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
func main() {
	if len(os.Args) == 3 && os.Args[1] == "check-network" {
		p, err := parseNetwork(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(p.Addr())
		return
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 {
			log.Fatal("Usage: snapd-panel [passwd|write|check-network ADDRESS/PREFIX]")
		}
		switch os.Args[1] {
		case "passwd":
			if err := passwd(); err != nil {
				log.Fatal(err)
			}
			return
		case "write":
			if os.Geteuid() != 0 {
				log.Fatal("Only the privileged change service can run this command.")
			}
			runWrite(os.Stdin, os.Stdout)
			return
		default:
			log.Fatal("Unknown command.")
		}
	}
	if os.Geteuid() == 0 {
		log.Fatal("Run the web service as the dedicated snapd-panel user.")
	}
	host, lan, err := network()
	if err != nil {
		log.Fatal(err)
	}
	d := &Desk{file: accountPath, host: host, lan: lan, plans: map[string]Plan{}, sessions: map[string]time.Time{}, failures: map[string]attempt{}, call: local, slots: make(chan struct{}, 5)}
	l, err := net.Listen("tcp4", d.host)
	if err != nil {
		log.Fatal(err)
	}
	d.reload()
	sensors.start()
	s := http.Server{Handler: d.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 65 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	s.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	log.Fatal(s.ServeTLS(l, "/etc/snapd-panel/server.crt", "/etc/snapd-panel/key.pem"))
}
