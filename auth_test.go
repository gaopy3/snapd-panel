package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "admin.json")
	d := &Desk{file: path, sessions: map[string]time.Time{}, failures: map[string]attempt{}, plans: map[string]Plan{}}
	d.reload()
	if _, s := d.login("a", "admin", "none"); s != 503 {
		t.Fatal("uninitialized access")
	}
	pass := random()
	if createAccount(path, []byte("tiny"), os.Getgid()) == nil {
		t.Fatal("weak password accepted")
	}
	set := func(password string) {
		if err := createAccount(path, []byte(password), os.Getgid()); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil || bytes.Contains(data, []byte(password)) {
			t.Fatal("credential storage")
		}
		d.reload()
	}
	set(pass)
	if _, s := d.login("a", "pi", pass); s != 401 {
		t.Fatal("wrong account")
	}
	if _, s := d.login("a", "admin", pass+"!"); s != 401 {
		t.Fatal("wrong password")
	}
	token, s := d.login("a", "admin", pass)
	if s != 200 || token == "" {
		t.Fatal("login")
	}
	d.reload()
	if _, ok := d.sessions[token]; !ok {
		t.Fatal("session lost")
	}
	d.plans["ticket"] = Plan{session: token}
	next := random()
	set(next)
	if len(d.sessions)+len(d.plans) != 0 {
		t.Fatal("reset retained sessions")
	}
	if _, s = d.login("a", "admin", pass); s != 401 {
		t.Fatal("old password")
	}
	d.failures["a"] = attempt{count: 6, until: time.Now().Add(time.Minute)}
	if _, s = d.login("a", "admin", next); s != 429 {
		t.Fatal("throttle")
	}
	if _, s = d.login("b", "admin", next); s != 200 {
		t.Fatal("reset failed")
	}
}

func TestPasswordBoundaries(t *testing.T) {
	for _, tc := range []struct {
		length int
		ok     bool
	}{{7, false}, {8, true}, {128, true}, {129, false}} {
		p := bytes.Repeat([]byte("é"), tc.length)
		if err := createAccount(filepath.Join(t.TempDir(), "account"), p, os.Getgid()); (err == nil) != tc.ok {
			t.Fatalf("length %d: %v", tc.length, err)
		}
	}
}
