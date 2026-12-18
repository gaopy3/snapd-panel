package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/term"
)

var errLength = errors.New("Choose a password with 8 to 128 characters.")

const accountPath = "/etc/snapd-panel/admin.json"
const adminName = "admin"
const formatVersion = "argon2id-v19-m32768-t3-p1"

type account struct {
	Format     string
	Salt, Hash []byte
}

func derive(password, salt []byte) []byte { return argon2.IDKey(password, salt, 3, 32*1024, 1, 32) }

func createAccount(path string, password []byte, gid int) error {
	if !utf8.Valid(password) || utf8.RuneCount(password) < 8 || utf8.RuneCount(password) > 128 || len(bytes.TrimSpace(password)) == 0 {
		return errLength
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

func passwd() error {
	if os.Geteuid() != 0 || !term.IsTerminal(0) {
		return errors.New("Run sudo /opt/snapd-panel/snapd-panel passwd in an interactive terminal on the device.")
	}
	group, err := user.LookupGroup("snapd-panel")
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(group.Gid)
	if err != nil {
		return err
	}
	fmt.Println("Snapd Panel admin password (independent of your Linux account)")
	fmt.Println("Enter 8 to 128 characters. Input is hidden.")
	if _, err := os.Stat(accountPath); err == nil {
		fmt.Println("Changing the password signs out all browsers.")
	}
	for {
		fmt.Print("New password: ")
		first, err := term.ReadPassword(0)
		fmt.Println()
		if err != nil {
			return err
		}
		if len(first) == 0 {
			return errors.New("Cancelled. Your password has not changed.")
		}
		fmt.Print("Repeat password: ")
		second, err := term.ReadPassword(0)
		fmt.Println()
		if err != nil {
			clear(first)
			return err
		}
		match := bytes.Equal(first, second)
		clear(second)
		if !match {
			clear(first)
			fmt.Println("Passwords do not match. Try again.")
			continue
		}
		err = createAccount(accountPath, first, gid)
		clear(first)
		if err != nil {
			if errors.Is(err, errLength) {
				fmt.Println(err)
				continue
			}
			return err
		}
		break
	}
	fmt.Println("Password saved.")
	if host, _, err := network(); err == nil {
		fmt.Printf("Sign in as admin at https://%s/\n", host)
	}
	if raw, err := os.ReadFile("/etc/snapd-panel/server.crt"); err == nil {
		if block, _ := pem.Decode(raw); block != nil {
			if cert, e := x509.ParseCertificate(block.Bytes); e == nil {
				digest := sha256.Sum256(cert.Raw)
				fmt.Printf("Certificate SHA-256  % X\n", digest)
			}
		}
	}
	return nil
}

// The file is replaced atomically by the administrator. Any change revokes
// existing sessions and outstanding confirmations on the next API request.
func (d *Desk) reload() {
	if d.file == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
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
	clear(d.plans)
	clear(d.failures)
	var a account
	if json.Unmarshal(raw, &a) == nil && a.Format == formatVersion && len(a.Hash) == 32 && len(a.Salt) == 16 {
		d.account = &a
	}
}

func (d *Desk) login(ip, username, password string) (string, int) {
	// Limit memory use on the Pi, independently of the session lock.
	if !d.loginMu.TryLock() {
		return "", 429
	}
	defer d.loginMu.Unlock()
	d.mu.Lock()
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
	d.reload()
	d.mu.Lock()
	defer d.mu.Unlock()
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
	token := random()
	d.sessions[token] = now.Add(lifetime)
	return token, 200
}
