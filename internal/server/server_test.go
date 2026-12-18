package server

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"snapd-panel/internal/auth"
	"snapd-panel/internal/sensors"
	"snapd-panel/internal/snapd"
)

func testServer(t *testing.T) (*server, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "admin.json")
	if err := auth.SetPassword(file, []byte("test-password"), os.Getgid()); err != nil {
		t.Fatal(err)
	}
	return newServer("192.0.2.150:8443", netip.MustParsePrefix("192.0.2.0/24"), file), file
}

func login(t *testing.T, d *server) string {
	t.Helper()
	origin := "https://" + d.host
	r := httptest.NewRequest("POST", origin+"/login", strings.NewReader(`{"username":"admin","password":"test-password"}`))
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "192.0.2.2:50000"
	w := httptest.NewRecorder()
	d.handler().ServeHTTP(w, r)
	cookies := w.Result().Cookies()
	if w.Code != 200 || len(cookies) != 1 || cookies[0].Name != cookieName || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Value == "" {
		t.Fatalf("login failed with status %d or invalid session cookie", w.Code)
	}
	return cookies[0].Value
}

func TestBoundSession(t *testing.T) {
	calls := 0
	d, file := testServer(t)
	good, other := login(t, d), login(t, d)
	d.call = func(_ context.Context, x snapd.Request) ([]byte, error) {
		calls++
		if x.Name != "redis" || x.Op != "apply" || x.Action != "install" || x.Channel != "latest/stable" {
			t.Fatalf("changed plan %v", x)
		}
		return []byte(`{"data":{"id":"12"}}`), nil
	}
	handler := d.handler()
	origin := "https://" + d.host
	api := func(from, token, body string, status int) string {
		r := httptest.NewRequest("POST", origin+"/api", strings.NewReader(body))
		r.Header.Set("Origin", from)
		r.Header.Set("Cookie", cookieName+"="+token)
		r.RemoteAddr = "192.0.2.9:45678"
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("expected %d got %d: %v", status, w.Code, w.Body)
		}
		return w.Body.String()
	}
	api(origin, "bad", `{"op":"overview"}`, 401)
	api("https://other.example", good, `{"op":"overview"}`, 403)
	api(origin, good, `{"op":"apply","action":"remove","name":"redis"}`, 400)
	api(origin, good, `{"op":"plan","name":"../redis","action":"install","rev":"2","channel":"latest/stable"}`, 400)
	api(origin, good, `{"op":"plan","name":"redis","action":"install","rev":"2","channel":"latest/edge"}`, 400)
	d.plans["old"] = plan{session: good, until: time.Now().Add(-time.Minute)}
	api(origin, good, `{"op":"confirm","ticket":"old"}`, 409)
	body := api(origin, good, `{"op":"plan","name":"redis","action":"install","rev":"2","channel":"latest/stable"}`, 200)
	var res struct{ Data struct{ Ticket string } }
	if json.Unmarshal([]byte(body), &res) != nil || len(res.Data.Ticket) != 64 || calls != 0 {
		t.Fatal("invalid plan")
	}
	confirm := `{"op":"confirm","name":"other","ticket":"` + res.Data.Ticket + `"}`
	api(origin, other, confirm, 409)
	api(origin, good, confirm, 200)
	api(origin, good, confirm, 409)
	if calls != 1 {
		t.Fatal("replay")
	}
	api(origin, good, `{"op":"plan","name":"redis","action":"install","rev":"2","channel":"latest/stable"}`, 200)
	if len(d.plans) != 1 {
		t.Fatal("missing confirmation")
	}
	if err := auth.SetPassword(file, []byte("new-password"), os.Getgid()); err != nil {
		t.Fatal(err)
	}
	api(origin, good, `{"op":"overview"}`, 401)
	if len(d.plans) != 0 {
		t.Fatal("password reset retained pending confirmations")
	}
}

func TestSensorAPI(t *testing.T) {
	d, _ := testServer(t)
	token := login(t, d)
	sensors.Start(t.Context())
	for _, valid := range []bool{false, true} {
		url := "https://" + d.host
		r := httptest.NewRequest("POST", url+"/api", strings.NewReader(`{"op":"sensors"}`))
		r.Header.Set("Origin", url)
		r.Header.Set("Content-Type", "application/json")
		if valid {
			r.Header.Set("Cookie", cookieName+"="+token)
		}
		r.RemoteAddr = "192.0.2.2:50000"
		w := httptest.NewRecorder()
		d.handler().ServeHTTP(w, r)
		if !valid {
			if w.Code != 401 {
				t.Fatal("sensors require authentication")
			}
			continue
		}
		var res struct{ Data []struct{ At int64 } }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil || len(res.Data) == 0 || res.Data[0].At == 0 {
			t.Fatal(w.Body.String())
		}
	}
}

func TestEmbeddedAssets(t *testing.T) {
	d, _ := testServer(t)
	handler := d.handler()
	for _, path := range []string{"/", "/app.js", "/zh-CN.js", "/style.css", "/logo.svg", "/assets.go"} {
		r := httptest.NewRequest("GET", "https://"+d.host+path, nil)
		r.RemoteAddr = "192.0.2.2:50000"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if path == "/assets.go" {
			if w.Code != 404 {
				t.Error("Go source exposed")
			}
		} else if w.Code != 200 || w.Body.Len() == 0 {
			t.Errorf("asset %s returned status %d and %d bytes", path, w.Code, w.Body.Len())
		}
	}
}
