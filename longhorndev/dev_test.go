package longhorndev

import (
	"reflect"
	"strings"
	"testing"

	lhnet "github.com/longhorn/go-common-libs/net"

	"github.com/longhorn/go-iscsi-helper/iscsidev"
	"github.com/longhorn/go-iscsi-helper/types"
)

func TestNewDeviceWithOptions(t *testing.T) {
	tests := []struct {
		name       string
		family     lhnet.IPFamily
		wantFamily lhnet.IPFamily
		wantErr    bool
	}{
		{name: "unspecified", family: lhnet.IPFamilyUnspecified, wantFamily: lhnet.IPFamilyUnspecified},
		{name: "ipv4", family: lhnet.IPFamilyIPv4, wantFamily: lhnet.IPFamilyIPv4},
		{name: "ipv6", family: lhnet.IPFamilyIPv6, wantFamily: lhnet.IPFamilyIPv6},
		{name: "upper case is normalized", family: "IPv6", wantFamily: lhnet.IPFamilyIPv6},
		{name: "invalid family", family: "bogus", wantErr: true},
	}
	creator := &LonghornDeviceCreator{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := creator.NewDeviceWithOptions("volume", 4096, types.FrontendTGTBlockDev, 60, 15, 542, iscsidev.DeviceOptions{IPFamily: tt.family})
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "invalid IP family") || service != nil {
					t.Fatalf("service/error = %v/%v, want an invalid IP family error", service, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			dev := service.(*LonghornDevice)
			if dev.options.IPFamily != tt.wantFamily {
				t.Fatalf("device family = %q, want %q", dev.options.IPFamily, tt.wantFamily)
			}
			if dev.scsiTimeout != 60 || dev.iscsiAbortTimeout != 15 || dev.iscsiTargetRequestTimeout != 542 {
				t.Fatal("options changed existing timeouts")
			}
			if tt.family == lhnet.IPFamilyUnspecified {
				legacy, err := creator.NewDevice("volume", 4096, types.FrontendTGTBlockDev, 60, 15, 542)
				if err != nil || !reflect.DeepEqual(service, legacy) {
					t.Fatalf("default constructor differs: %v", err)
				}
			}
		})
	}
}
