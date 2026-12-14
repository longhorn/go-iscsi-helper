package iscsidev

import (
	"strings"
	"testing"
)

// TestNewDeviceWithOptions checks that an invalid IP family is rejected before
// the constructor looks for the iscsid process.
func TestNewDeviceWithOptions(t *testing.T) {
	dev, err := NewDeviceWithOptions("volume", "/socket", "longhorn", "size=4096", 60, 15, DeviceOptions{IPFamily: "bogus"})
	if err == nil || !strings.Contains(err.Error(), "invalid IP family") || dev != nil {
		t.Fatalf("device/error = %v/%v, want an invalid IP family error", dev, err)
	}
}
