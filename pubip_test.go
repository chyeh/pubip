package pubip

import (
	"net"
	"testing"
)

func TestIsValidate(t *testing.T) {
	tests := []struct {
		input    []net.IP
		expected net.IP
	}{
		{nil, nil},
		{[]net.IP{}, nil},
		{[]net.IP{net.ParseIP("192.168.1.1")}, nil},
		{[]net.IP{net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.1")}, nil},
		{[]net.IP{net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.1")}, net.ParseIP("192.168.1.1")},
		{[]net.IP{net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.2")}, nil},
		{[]net.IP{net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.2")}, nil},
		// Dual-stack: three identical IPv4 plus one IPv6 should still yield IPv4 (#1).
		{[]net.IP{
			net.ParseIP("192.168.1.1"),
			net.ParseIP("192.168.1.1"),
			net.ParseIP("192.168.1.1"),
			net.ParseIP("2001:db8::1"),
		}, net.ParseIP("192.168.1.1")},
		// Dual-stack: three identical IPv6 plus one IPv4 should yield IPv6 (#1).
		{[]net.IP{
			net.ParseIP("2001:db8::1"),
			net.ParseIP("2001:db8::1"),
			net.ParseIP("2001:db8::1"),
			net.ParseIP("192.168.1.1"),
		}, net.ParseIP("2001:db8::1")},
		// Mixed disagreeing dual-stack without a 3-vote family fails.
		{[]net.IP{
			net.ParseIP("192.168.1.1"),
			net.ParseIP("192.168.1.1"),
			net.ParseIP("2001:db8::1"),
			net.ParseIP("2001:db8::2"),
		}, nil},
	}
	for i, v := range tests {
		actual, _ := validate(v.input)
		expected := v.expected
		t.Logf("Check case %d: %s(actual) == %s(expected)", i, actual, expected)
		if (actual == nil) != (expected == nil) || (actual != nil && !actual.Equal(expected)) {
			t.Errorf("Error on case %d: %s(actual) != %s(expected)", i, actual, expected)
		}
	}
}
