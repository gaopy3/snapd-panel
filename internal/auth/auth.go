package auth

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

var ErrLength = errors.New("Choose a password with 8 to 128 characters.")

const AccountPath = "/etc/snapd-panel/admin.json"
const adminName = "admin"
const formatVersion = "argon2id-v19-m32768-t3-p1"

type account struct {
	Format     string
	Salt, Hash []byte
}

func derive(password, salt []byte) []byte { return argon2.IDKey(password, salt, 3, 32*1024, 1, 32) }

func SetPassword(path string, password []byte, gid int) error {
	if !utf8.Valid(password) || utf8.RuneCount(password) < 8 || utf8.RuneCount(password) > 128 || len(bytes.TrimSpace(password)) == 0 {
		return ErrLength
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	record := account{formatVersion, salt, derive(password, salt)}
	f, err := os.CreateTemp(filepath.Dir(path), ".admin-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err = json.NewEncoder(f).Encode(record); err != nil {
		return err
	}
	if err = f.Chown(-1, gid); err != nil {
		return err
	}
	if err = f.Chmod(0640); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

const Lifetime = 7 * 24 * time.Hour

type Manager struct {
	file     string
	loginMu  sync.Mutex
	mu       sync.Mutex
	account  *account
	version  [32]byte
	sessions map[string]time.Time
	failures map[string]attempt
	onReset  func()
}

type attempt struct {
	count int
	until time.Time
}

// New watches for credential changes at login and session checks.
// onReset runs under the session lock and must not call back into Manager.
func New(file string, onReset func()) *Manager {
	return &Manager{file: file, sessions: make(map[string]time.Time), failures: make(map[string]attempt), onReset: onReset}
}

// NewToken returns a random 256-bit session or confirmation identifier.
func NewToken() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}

// Session checks the current credentials before trusting a browser cookie.
func (d *Manager) Session(token string, logout bool) (active, configured bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.reloadLocked()
	active = time.Now().Before(d.sessions[token])
	if !active || logout {
		delete(d.sessions, token)
	}
	return active, d.account != nil
}

// The file is replaced atomically by the administrator. Any change revokes
// existing sessions and outstanding confirmations on the next API request.
func (d *Manager) reloadLocked() {
	raw, err := os.ReadFile(d.file)
	if err != nil {
		raw = nil
	}
	version := sha256.Sum256(raw)
	if version == d.version {
		return
	}
	d.version = version
	d.account = nil
	clear(d.sessions)
	if d.onReset != nil {
		d.onReset()
	}
	clear(d.failures)
	var a account
	if json.Unmarshal(raw, &a) == nil && a.Format == formatVersion && len(a.Hash) == 32 && len(a.Salt) == 16 {
		d.account = &a
	}
}

func (d *Manager) Login(ip, username, password string) (string, int) {
	// Limit memory use on the Pi, independently of the session lock.
	if !d.loginMu.TryLock() {
		return "", 429
	}
	defer d.loginMu.Unlock()
	d.mu.Lock()
	d.reloadLocked()
	record := d.account
	if record == nil {
		d.mu.Unlock()
		return "", 503
	}
	now := time.Now()
	a := d.failures[ip]
	if !now.Before(a.until) {
		a = attempt{until: now.Add(time.Minute)}
	}
	if a.count >= 6 {
		d.mu.Unlock()
		return "", 429
	}
	d.mu.Unlock()
	hash := derive([]byte(password), record.Salt)
	match := subtle.ConstantTimeCompare(record.Hash, hash) == 1 && strings.TrimSpace(username) == adminName
	clear(hash)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.reloadLocked()
	if !match || d.account != record {
		a.count++
		d.failures[ip] = a
		return "", 401
	}
	delete(d.failures, ip)
	for key, until := range d.sessions {
		if !now.Before(until) {
			delete(d.sessions, key)
		}
	}
	token := NewToken()
	d.sessions[token] = now.Add(Lifetime)
	return token, 200
}
