package auth

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "admin.json")
	d := New(path, nil)
	if _, s := d.Login("a", "admin", "none"); s != 503 {
		t.Fatal("uninitialized access")
	}
	pass := NewToken()
	if SetPassword(path, []byte("tiny"), os.Getgid()) == nil {
		t.Fatal("weak password accepted")
	}
	set := func(password string) {
		if err := SetPassword(path, []byte(password), os.Getgid()); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil || bytes.Contains(data, []byte(password)) {
			t.Fatal("credential storage")
		}
	}
	set(pass)
	if _, s := d.Login("a", "pi", pass); s != 401 {
		t.Fatal("wrong account")
	}
	if _, s := d.Login("a", "admin", pass+"!"); s != 401 {
		t.Fatal("wrong password")
	}
	token, s := d.Login("a", "admin", pass)
	if s != 200 || token == "" {
		t.Fatal("login")
	}
	if active, configured := d.Session(token, false); !active || !configured {
		t.Fatal("session lost")
	}
	next := NewToken()
	set(next)
	if active, configured := d.Session(token, false); active || !configured || len(d.sessions) != 0 {
		t.Fatal("reset retained sessions")
	}
	if _, s = d.Login("a", "admin", pass); s != 401 {
		t.Fatal("old password")
	}
	d.failures["a"] = attempt{count: 6, until: time.Now().Add(time.Minute)}
	if _, s = d.Login("a", "admin", next); s != 429 {
		t.Fatal("throttle")
	}
	token, s = d.Login("b", "admin", next)
	if s != 200 {
		t.Fatal("reset failed")
	}
	d.Session(token, true)
	if active, _ := d.Session(token, false); active {
		t.Fatal("logout retained session")
	}
}

func TestPasswordBoundaries(t *testing.T) {
	for _, tc := range []struct {
		length int
		ok     bool
	}{{7, false}, {8, true}, {128, true}, {129, false}} {
		p := bytes.Repeat([]byte("é"), tc.length)
		if err := SetPassword(filepath.Join(t.TempDir(), "account"), p, os.Getgid()); (err == nil) != tc.ok {
			t.Fatalf("length %d: %v", tc.length, err)
		}
	}
}
