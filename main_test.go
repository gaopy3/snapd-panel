package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBoundSession(t *testing.T) {
	calls := 0
	d := &Desk{lan: testLAN, host: "127.0.0.1:21111", sessions: map[string]time.Time{"good": time.Now().Add(time.Hour), "other": time.Now().Add(time.Hour)}, plans: make(map[string]Plan), slots: make(chan struct{}, 2),
		call: func(_ context.Context, x Request) ([]byte, error) {
			calls++
			if x.Name != "redis" || x.Op != "apply" || x.Action != "install" || x.Channel != "latest/stable" {
				t.Fatalf("changed plan %v", x)
			}
			return []byte(`{"data":{"id":"12"}}`), nil
		}}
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
	api("https://other.example", "good", `{"op":"overview"}`, 403)
	api(origin, "good", `{"op":"apply","action":"remove","name":"redis"}`, 400)
	api(origin, "good", `{"op":"plan","name":"../redis","action":"install","rev":"2","channel":"latest/stable"}`, 400)
	api(origin, "good", `{"op":"plan","name":"redis","action":"install","rev":"2","channel":"latest/edge"}`, 400)
	d.plans["old"] = Plan{until: time.Now().Add(-time.Minute)}
	api(origin, "good", `{"op":"confirm","ticket":"old"}`, 409)
	body := api(origin, "good", `{"op":"plan","name":"redis","action":"install","rev":"2","channel":"latest/stable"}`, 200)
	var res struct{ Data struct{ Ticket string } }
	if json.Unmarshal([]byte(body), &res) != nil || len(res.Data.Ticket) != 64 || calls != 0 {
		t.Fatal("invalid plan")
	}
	confirm := `{"op":"confirm","name":"other","ticket":"` + res.Data.Ticket + `"}`
	api(origin, "other", confirm, 409)
	api(origin, "good", confirm, 200)
	api(origin, "good", confirm, 409)
	if calls != 1 {
		t.Fatal("replay")
	}
}
