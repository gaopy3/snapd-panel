package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSensorSources(t *testing.T) {
	root := t.TempDir()

	write := func(path, value string) {
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if cpuTemp(root) != nil {
		t.Fatal("missing sensor became zero")
	}
	write("thermal/thermal_zone0/type", "gpu-thermal")
	write("thermal/thermal_zone0/temp", "69000")
	write("thermal/thermal_zone1/type", "cpu-thermal")
	write("thermal/thermal_zone1/temp", "44303")
	if *cpuTemp(root) != 44.303 {
		t.Fatal("wrong temperature")
	}
	write("thermal/thermal_zone1/temp", "broken")
	write("hwmon/hwmon0/name", "cpu_thermal")
	write("hwmon/hwmon0/temp1_input", "41000")
	if *cpuTemp(root) != 41 {
		t.Fatal("fallback")
	}
}

func TestCPUUsage(t *testing.T) {
	a := parseCPU("cpu 10 0 20 50 10 0 0 0 45 6")
	b := parseCPU("cpu 20 0 30 100 20 0 0 0 80 10")
	var s sample
	s.load(a, b)
	if *s.Usage != .25 {
		t.Fatal("load")
	}
	for _, pair := range [][2]*counters{{nil, b}, {b, a}, {a, a}, {a, parseCPU("cpu ?")}} {
		x := sample{}
		x.load(pair[0], pair[1])
		if x.Usage != nil {
			t.Fatal("invalid delta")
		}
	}
	if av := loadAverages("0.12 0.25 3.14 1/128 624"); len(av) != 3 || av[2] != 3.14 {
		t.Fatal(av)
	}
	if loadAverages("nan 1 2") != nil || loadAverages("") != nil {
		t.Fatal("invalid data")
	}
}

func TestSensorAPI(t *testing.T) {
	// Test-only instance. No account file, network listener or production session.
	d := Desk{lan: testLAN, host: "192.0.2.150:8443", sessions: map[string]time.Time{"test": time.Now().Add(time.Minute)}}
	sensors.collect()
	for _, valid := range []bool{false, true} {
		url := "https://" + d.host
		r := httptest.NewRequest("POST", url+"/api", strings.NewReader(`{"op":"sensors"}`))
		r.Header.Set("Origin", url)
		r.Header.Set("Content-Type", "application/json")
		if valid {
			r.Header.Set("Cookie", cookieName+"=test")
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
		var res struct{ Data []sample }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil || len(res.Data) == 0 {
			t.Fatal(w.Body.String())
		}
	}
}

// Run explicitly on the device as the service account. Never open a listener
// or consult the deployed password file.
func TestDeviceReadings(t *testing.T) {
	if os.Getenv("SNAPD_PANEL_DEVICE_TEST") != "1" {
		t.Skip("device check")
	}
	m := new(monitor)
	m.collect()
	time.Sleep(sampleInterval)
	m.collect()
	info := object{}
	if err := hardware(info); err != nil {
		t.Fatal(err)
	}
	info["sensors"] = m.snapshot()
	last := m.snapshot()[1]
	if last.Temp == nil || last.Usage == nil || len(last.Averages) != 3 || last.Cores == 0 {
		t.Fatal("incomplete readings", last)
	}
	out, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(out))
}
