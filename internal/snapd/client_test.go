package snapd

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type mockTransport func(*http.Request) (*http.Response, error)

func (f mockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestHelper(t *testing.T) {
	var writes []object
	confinement := "strict"
	mock := mockTransport(func(r *http.Request) (*http.Response, error) {
		out := httptest.NewRecorder()
		if r.Method == "POST" {
			var params object
			if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
				t.Fatal(err)
			}
			params["path"] = r.URL.Path
			writes = append(writes, params)
			out.WriteString(`{"type":"async","change":"13"}`)
		} else {
			var data any
			switch r.URL.RequestURI() {
			case "/v2/snaps?select=all":
				data = []object{{"name": "hello-world", "type": "app", "status": "active", "revision": "29"}, {"name": "hello-world", "status": "installed", "revision": 28}}
			case "/v2/find?name=redis":
				data = []object{{"name": "redis", "type": "app", "channels": object{"latest/stable": object{"revision": 13, "confinement": confinement}}}}
			case "/v2/apps?select=service":
				data = []object{{"name": "worker", "snap": "hello-world", "daemon": "simple"}}
			default:
				t.Fatal(r.URL)
			}
			json.NewEncoder(out).Encode(object{"result": data})
		}
		return out.Result(), nil
	})
	s := snapAPI{&http.Client{Transport: mock}}
	run := func(x Request, want object) {
		t.Helper()
		writes = nil
		result, err := s.submit(context.Background(), x)
		if want == nil {
			if err == nil || len(writes) != 0 {
				t.Fatal("unsafe", x)
			}
			return
		}
		if err != nil || !reflect.DeepEqual(result, object{"id": "13"}) || !reflect.DeepEqual(writes, []object{want}) {
			t.Fatal(x, writes, err)
		}
	}
	x := Request{Op: "apply", Name: "hello-world", Rev: "29", Service: "worker"}
	for _, act := range []string{"remove", "revert", "refresh"} {
		x.Action = act
		run(x, object{"action": act, "path": "/v2/snaps/hello-world"})
	}
	for _, act := range []string{"start", "stop", "restart"} {
		x.Action = act
		run(x, object{"action": act, "path": "/v2/apps", "names": []any{"hello-world.worker"}})
	}
	x.Service = "other"
	run(x, nil)
	x.Action = "remove"
	x.Rev = "28"
	run(x, nil)
	x.Rev = "29"
	for _, bad := range []string{"core", "snapd", "core20", "invalid/name", "not-installed"} {
		x.Name = bad
		run(x, nil)
	}
	x = Request{Op: "apply", Name: "redis", Action: "install", Rev: "13", Channel: "latest/stable"}
	run(x, object{"path": "/v2/snaps/redis", "action": "install", "channel": "latest/stable"})
	x.Channel = "latest/edge"
	run(x, nil)
	x.Channel = "latest/stable"
	x.Rev = "14"
	run(x, nil)
	x.Rev = "13"
	confinement = "classic"
	run(x, nil)
	var out strings.Builder
	RunWrite(strings.NewReader("{\"op\":\"apply\",\"name\":\"core\",\"action\":\"remove\",\"rev\":\"1\"}\n"), &out)
	if !strings.Contains(out.String(), "Protected system snap") {
		t.Fatal(out.String())
	}
}
