package network

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
)

const networkPath = "/etc/snapd-panel/network"
const port = "8443"

// Parse validates a private IPv4 host and its prefix. The host part selects a single listening address. The prefix restricts
// clients to a private IPv4 subnet, independent of proxy headers.
func Parse(value string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(value))
	if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() {
		return netip.Prefix{}, errors.New("supply a private IPv4 host address with a prefix, e.g. 10.20.30.40/24")
	}
	for _, block := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		private := netip.MustParsePrefix(block)
		if private.Contains(p.Addr()) && p.Bits() >= private.Bits() && p.Bits() < 32 {
			mask := uint32(1)<<(32-p.Bits()) - 1
			a := p.Addr().As4()
			host := (uint32(a[0])<<24 | uint32(a[1])<<16 | uint32(a[2])<<8 | uint32(a[3])) & mask
			if p.Bits() < 31 && (host == 0 || host == mask) {
				break
			}
			return p, nil
		}
	}
	return netip.Prefix{}, errors.New("use a host address on a private LAN with a valid client subnet")
}

// Load returns the listening address and permitted client subnet.
func Load() (string, netip.Prefix, error) {
	raw, err := os.ReadFile(networkPath)
	if err != nil {
		return "", netip.Prefix{}, err
	}
	p, err := Parse(string(raw))
	if err != nil {
		return "", netip.Prefix{}, err
	}
	return net.JoinHostPort(p.Addr().String(), port), p.Masked(), nil
}
