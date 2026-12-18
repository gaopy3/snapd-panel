package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

type object = map[string]any
type snapAPI struct{ client *http.Client }

func newSnapAPI(socket string) snapAPI {
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}, IdleConnTimeout: 30 * time.Second, MaxConnsPerHost: 6}
	return snapAPI{&http.Client{Transport: tr, Timeout: 24 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

var daemon = newSnapAPI("/run/snapd.socket")

// Only fixed routes and validated names reach this client.
func (s snapAPI) call(ctx context.Context, path string, body object, dst any) error {
	method := "GET"
	var data io.Reader
	if body != nil {
		method = "POST"
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		data = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://localhost/v2/"+path, data)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return errors.New("Could not reach snapd.")
	}
	defer res.Body.Close()
	var response struct {
		Type, Change string
		Result       json.RawMessage
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 24<<20)).Decode(&response); err != nil {
		return errors.New("Invalid or oversized response from snapd.")
	}
	if response.Type == "error" || res.StatusCode >= 300 {
		var detail struct{ Message string }
		if json.Unmarshal(response.Result, &detail) == nil && detail.Message != "" {
			return errors.New(detail.Message)
		}
		return errors.New(res.Status)
	}
	if body != nil {
		if response.Type != "async" || !revision.MatchString(response.Change) {
			return errors.New("No change ID was returned. Check the activity log.")
		}
		*dst.(*string) = response.Change
		return nil
	}
	return json.Unmarshal(response.Result, dst)
}

func (s snapAPI) rows(ctx context.Context, path string) ([]object, error) {
	var rows []object
	err := s.call(ctx, path, nil, &rows)
	if rows == nil {
		rows = []object{}
	}
	return rows, err
}

func (s snapAPI) exact(ctx context.Context, name string) (object, error) {
	items, err := s.rows(ctx, "find?name="+url.QueryEscape(name))
	if err != nil {
		return nil, err
	}
	for _, p := range items {
		if p["name"] == name {
			return p, nil
		}
	}
	return nil, errors.New("This snap is unavailable for the device architecture.")
}

func hardware(info object) error {
	model, err := os.ReadFile("/proc/device-tree/model")
	if err != nil {
		return err
	}
	info["model"] = strings.TrimRight(string(model), "\x00")
	info["host"], _ = os.Hostname()
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return err
	}
	mem := map[string]uint64{}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && (fields[0] == "MemAvailable:" || fields[0] == "MemTotal:") {
			n, e := strconv.ParseUint(fields[1], 10, 64)
			if e != nil {
				return e
			}
			mem[fields[0]] = n * 1024
		}
	}
	total := mem["MemTotal:"]
	info["memory"] = []uint64{total - mem["MemAvailable:"], total}
	var st syscall.Statfs_t
	if err = syscall.Statfs("/", &st); err != nil {
		return err
	}
	size := uint64(st.Bsize)
	info["disk"] = []uint64{(st.Blocks - st.Bfree) * size, st.Blocks * size}
	info["free"] = st.Bavail * size
	info["sensors"] = sensors.snapshot()
	return nil
}

func (s snapAPI) overview(ctx context.Context) (any, error) {
	var system object
	if err := s.call(ctx, "system-info", nil, &system); err != nil {
		return nil, err
	}
	info := object{}
	for _, k := range []string{"architecture", "confinement", "version", "refresh", "os-release"} {
		info[k] = system[k]
	}
	if err := hardware(info); err != nil {
		return nil, err
	}
	changes, err := s.rows(ctx, "changes?select=all")
	if err != nil {
		return nil, err
	}
	id := func(i int) int { n, _ := strconv.Atoi(fmt.Sprint(changes[i]["id"])); return n }
	sort.Slice(changes, func(i, j int) bool { return id(i) > id(j) })
	recent := []object{}
	for i, c := range changes {
		if i >= 80 && c["ready"] == true {
			continue
		}
		delete(c, "data")
		tasks, _ := c["tasks"].([]any)
		for _, task := range tasks {
			t, _ := task.(object)
			delete(t, "log")
		}
		recent = append(recent, c)
	}
	snaps, err := s.rows(ctx, "snaps?select=all")
	if err != nil {
		return nil, err
	}
	apps, err := s.rows(ctx, "apps")
	if err != nil {
		return nil, err
	}
	return object{"info": info, "changes": recent, "snaps": snaps, "apps": apps}, nil
}

func (s snapAPI) query(ctx context.Context, x Request) (any, error) {
	switch x.Op {
	case "overview":
		return s.overview(ctx)
	case "updates":
		return s.rows(ctx, "find?select=refresh")
	case "search":
		q := strings.TrimSpace(x.Q)
		if q == "" || utf8.RuneCountInString(q) > 70 {
			return nil, errors.New("Enter 1 to 70 characters.")
		}
		rows, err := s.rows(ctx, "find?q="+url.QueryEscape(q))
		return rows[:min(len(rows), 60)], err
	case "featured":
		names := []string{"redis", "docker", "postgresql", "mysql", "htop", "mosquitto"}
		items := make([]object, len(names))
		var wg sync.WaitGroup
		for i, name := range names {
			wg.Add(1)
			go func() { defer wg.Done(); items[i], _ = s.exact(ctx, name) }()
		}
		wg.Wait()
		result := []object{}
		for _, p := range items {
			if p != nil {
				result = append(result, p)
			}
		}
		if len(result) == 0 {
			return nil, errors.New("Could not reach the store. Check the network and try again.")
		}
		return result, nil
	case "access":
		var conn struct {
			Plugs []struct {
				Snap, Plug, Interface string
				Connections           []struct{ Snap, Slot string }
			}
		}
		if err := s.call(ctx, "connections?select=all&snap="+url.QueryEscape(x.Name), nil, &conn); err != nil {
			return nil, err
		}
		items := []object{}
		for _, p := range conn.Plugs {
			if p.Snap != x.Name {
				continue
			}
			targets := []string{}
			for _, c := range p.Connections {
				targets = append(targets, c.Snap+":"+c.Slot)
			}
			items = append(items, object{"plug": p.Plug, "interface": p.Interface, "to": targets})
		}
		return items, nil
	case "detail":
		return s.exact(ctx, x.Name)
	}
	return nil, errors.New("Unknown query.")
}

var protected = regexp.MustCompile("^(core[0-9]*|snapd|snapd-desktop-integration)$")
var letter = regexp.MustCompile("[a-z]")

// This function runs in the socket-activated helper. Never trust the web process.
func (s snapAPI) submit(ctx context.Context, x Request) (any, error) {
	if x.Op != "apply" || !validAction(x) || !letter.MatchString(x.Name) {
		return nil, errors.New("Invalid change request.")
	}
	if protected.MatchString(x.Name) {
		return nil, errors.New("Protected system snap.")
	}
	rows, err := s.rows(ctx, "snaps?select=all")
	if err != nil {
		return nil, err
	}
	var current object
	previous := false
	for _, p := range rows {
		if p["name"] != x.Name {
			continue
		}
		if x.Action == "install" {
			return nil, errors.New("This snap is already installed. Refresh the page.")
		}
		switch p["status"] {
		case "active":
			current = p
		case "installed":
			previous = true
		}
	}
	path := "snaps/" + x.Name
	payload := object{"action": x.Action}
	if x.Action == "install" {
		pkg, err := s.exact(ctx, x.Name)
		if err != nil {
			return nil, err
		}
		channels, _ := pkg["channels"].(object)
		entry, _ := channels[x.Channel].(object)
		if pkg["type"] != "app" || entry["confinement"] != "strict" || fmt.Sprint(entry["revision"]) != x.Rev {
			return nil, errors.New("Review the app, revision and confinement again.")
		}
		payload["channel"] = x.Channel
	} else {
		if current["type"] != "app" || fmt.Sprint(current["revision"]) != x.Rev {
			return nil, errors.New("The snap has changed or is a system component.")
		}
		switch x.Action {
		case "start", "stop", "restart":
			services, err := s.rows(ctx, "apps?select=service")
			if err != nil {
				return nil, err
			}
			found := false
			for _, svc := range services {
				kind, _ := svc["daemon"].(string)
				if svc["snap"] == x.Name && svc["name"] == x.Service && kind != "" {
					found = true
					break
				}
			}
			if !found {
				return nil, errors.New("No matching service found.")
			}
			path = "apps"
			payload["names"] = []string{x.Name + "." + x.Service}
		case "revert":
			if !previous {
				return nil, errors.New("No previous revision is available.")
			}
		}
	}
	var change string
	if err = s.call(ctx, path, payload, &change); err != nil {
		return nil, err
	}
	return object{"id": change}, nil
}

func response(value any, err error) []byte {
	if err != nil {
		out, _ := json.Marshal(object{"error": err.Error()})
		return out
	}
	out, _ := json.Marshal(object{"data": value})
	return out
}

func runWrite(in io.Reader, out io.Writer) {
	line, err := bufio.NewReader(io.LimitReader(in, 8193)).ReadBytes('\n')
	var x Request
	if err != nil || len(line) > 8192 || json.Unmarshal(line, &x) != nil {
		fmt.Fprintln(out, `{"error":"Invalid request."}`)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 52*time.Second)
	defer cancel()
	out.Write(response(daemon.submit(ctx, x)))
}
