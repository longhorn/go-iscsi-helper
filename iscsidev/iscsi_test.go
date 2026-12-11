package iscsidev

import (
	"strings"
	"testing"

	lhnet "github.com/longhorn/go-common-libs/net"
)

// TestNewDeviceWithOptions checks that an invalid IP family is rejected before
// the constructor looks for the iscsid process.
func TestNewDeviceWithOptions(t *testing.T) {
	for _, family := range []lhnet.IPFamily{"bogus", "ipv4 "} {
		t.Run(string(family), func(t *testing.T) {
			dev, err := NewDeviceWithOptions("volume", "/socket", "longhorn", "size=4096", 60, 15, DeviceOptions{IPFamily: family})
			if err == nil || !strings.Contains(err.Error(), "invalid IP family") || dev != nil {
				t.Fatalf("device/error = %v/%v, want an invalid IP family error", dev, err)
			}
		})
	}
}
