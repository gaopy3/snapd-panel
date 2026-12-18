package main

import (
	"net/netip"
	"testing"
)

func TestNetwork(t *testing.T) {
	for _, v := range []string{"10.20.30.40/24", "172.16.4.5/16", "192.168.8.4/24"} {
		if _, err := parseNetwork(v); err != nil {
			t.Fatal(v, err)
		}
	}
	for _, v := range []string{"", "10.2.3.4", "0.0.0.0/0", "10.1.2.3/7", "10.2.3.0/24", "10.2.3.255/24", "10.2.3.4/32", "172.16.0.1/8", "203.0.113.6/24", "::1/128", "10.0.0.1/24\nextra"} {
		if _, err := parseNetwork(v); err == nil {
			t.Fatal(v)
		}
	}
}

var testLAN = netip.MustParsePrefix("192.0.2.0/24")
