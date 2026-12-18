package snapd

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"regexp"
)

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

var packageName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var revision = regexp.MustCompile(`^[0-9]{1,12}$`)
var serviceName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$`)
var track = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,50}/stable$`)

func ValidName(name string) bool {
	return len(name) <= 40 && packageName.MatchString(name)
}

func (x Request) ValidAction() bool {
	if !ValidName(x.Name) || !revision.MatchString(x.Rev) {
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

// Run sends reads to snapd and forwards confirmed changes to the privileged helper.
func Run(ctx context.Context, x Request) ([]byte, error) {
	if x.Op != "apply" {
		return response(daemon.query(ctx, x)), nil
	}
	c, err := (&net.Dialer{}).DialContext(ctx, "unix", "/run/snapd-panel-write.sock")
	if err != nil {
		return nil, errors.New("Could not reach the local change service.")
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	c.SetDeadline(deadline)
	var out []byte
	if err = json.NewEncoder(c).Encode(x); err == nil {
		out, err = io.ReadAll(io.LimitReader(c, 65536))
	}
	if err != nil || !json.Valid(out) {
		return nil, errors.New("No valid response from the change service. Check the activity log.")
	}
	return out, nil
}
