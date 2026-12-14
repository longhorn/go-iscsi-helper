package util

import (
	"testing"

	lhnet "github.com/longhorn/go-common-libs/net"
)

// TestGetIPToHostByFamily checks that the unspecified family returns the
// result of GetIPToHost, and that an explicit family uses the pod-network
// selection of go-common-libs and does not fall back to the host default IP
// discovery. The address selection itself is tested in go-common-libs.
func TestGetIPToHostByFamily(t *testing.T) {
	tests := []struct {
		name    string
		family  lhnet.IPFamily
		podIP   string
		wantIP  string
		wantErr bool
	}{
		{name: "unspecified with ipv4 POD_IP", family: lhnet.IPFamilyUnspecified, podIP: "192.0.2.10", wantIP: "192.0.2.10"},
		{name: "unspecified with ipv6 POD_IP in canonical form", family: lhnet.IPFamilyUnspecified, podIP: "2001:0db8::10", wantIP: "2001:db8::10"},
		{name: "unspecified with invalid POD_IP", family: lhnet.IPFamilyUnspecified, podIP: "invalid", wantErr: true},
		{name: "ipv4 POD_IP of the family", family: lhnet.IPFamilyIPv4, podIP: "192.0.2.10", wantIP: "192.0.2.10"},
		{name: "ipv6 POD_IP of the family in canonical form", family: lhnet.IPFamilyIPv6, podIP: "2001:0db8::10", wantIP: "2001:db8::10"},
		{name: "ipv4 without POD_IP", family: lhnet.IPFamilyIPv4, wantErr: true},
		{name: "ipv6 without POD_IP", family: lhnet.IPFamilyIPv6, wantErr: true},
		{name: "ipv4 with invalid POD_IP", family: lhnet.IPFamilyIPv4, podIP: "invalid", wantErr: true},
		{name: "ipv6 with ipv4 POD_IP", family: lhnet.IPFamilyIPv6, podIP: "192.0.2.10", wantErr: true},
		{name: "invalid family", family: lhnet.IPFamily("bogus"), podIP: "192.0.2.10", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(lhnet.EnvPodIP, tt.podIP)
			ip, err := GetIPToHostByFamily(tt.family)
			if (err != nil) != tt.wantErr || ip != tt.wantIP {
				t.Fatalf("IP/error = %q/%v, want %q/error %v", ip, err, tt.wantIP, tt.wantErr)
			}
		})
	}

	// Without POD_IP, the unspecified family uses the host default IP
	// discovery of GetIPToHost, so compare the two results.
	t.Run("unspecified without POD_IP", func(t *testing.T) {
		t.Setenv(lhnet.EnvPodIP, "")
		want, wantErr := GetIPToHost()
		ip, err := GetIPToHostByFamily(lhnet.IPFamilyUnspecified)
		if ip != want || (err == nil) != (wantErr == nil) || (err != nil && err.Error() != wantErr.Error()) {
			t.Fatalf("unspecified = %q/%v, GetIPToHost = %q/%v", ip, err, want, wantErr)
		}
	})
}
