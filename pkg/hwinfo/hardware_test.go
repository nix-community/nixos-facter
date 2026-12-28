package hwinfo_test

import (
	"testing"

	"github.com/numtide/nixos-facter/pkg/hwinfo"
	"github.com/stretchr/testify/require"
)

func TestScrubSerials(t *testing.T) {
	t.Parallel()

	device := hwinfo.HardwareDevice{
		Serial: "S4EWNX0R123456",
		Model:  "Samsung SSD 970",
		UnixDeviceNames: []string{
			"/dev/disk/by-id/nvme-Samsung_SSD_970_S4EWNX0R123456",
			"/dev/disk/by-id/wwn-0x5002538e40a1b2c3",
			"/dev/disk/by-path/pci-0000:00:1f.2-ata-1",
			"/dev/disk/by-path/pci-0000:01:00.0-sas-phy3-lun-0",
			"/dev/disk/by-path/pci-0000:01:00.0-sas-0x5000c50012345678-lun-0",
			"/dev/disk/by-path/pci-0000:01:00.0-sas-exp0x5003048012345678-phy3-lun-0",
			"/dev/disk/by-path/pci-0000:02:00.0-fc-0x500507630300c562-lun-0",
			"/dev/disk/by-path/pci-0000:04:00.0-sas-phy4-lun-0x0100000000000000",
			"/dev/disk/by-path/pci-0000:03:00.0-ieee1394-0x0010b90012345678",
			"/dev/input/by-id/usb-Vendor_Keyboard_0123456789-event-kbd",
			"/dev/sda",
			"enx001122334455",
		},
		Resources: []hwinfo.Resource{
			&hwinfo.ResourceFc{WwpnOk: true, Wwpn: 0x500507630300c562, PortIDOk: true, PortID: 1},
		},
	}

	device.ScrubSerials()

	require.Equal(t, hwinfo.HardwareDevice{
		Model: "Samsung SSD 970",
		UnixDeviceNames: []string{
			"/dev/disk/by-path/pci-0000:00:1f.2-ata-1",
			"/dev/disk/by-path/pci-0000:01:00.0-sas-phy3-lun-0",
			"/dev/disk/by-path/pci-0000:04:00.0-sas-phy4-lun-0x0100000000000000",
			"/dev/sda",
			"enx001122334455",
		},
		Resources: []hwinfo.Resource{
			&hwinfo.ResourceFc{PortIDOk: true, PortID: 1},
		},
	}, device)
}

func TestDropEphemeral(t *testing.T) {
	t.Parallel()

	device := hwinfo.HardwareDevice{
		UnixDeviceName2: "/dev/input/mouse0",
		UnixDeviceNames: []string{
			"/dev/disk/by-diskseq/1",
			"/dev/disk/by-path/pci-0000:04:00.0-nvme-1",
			"/dev/input/by-path/pci-0000:00:15.0-platform-i2c_designware.0-event-mouse",
			"/dev/input/event14",
			"/dev/input/js0",
			"/dev/input/mice",
			"/dev/input/mouse3",
		},
	}

	device.DropEphemeral()

	require.Equal(t, hwinfo.HardwareDevice{
		UnixDeviceNames: []string{
			"/dev/disk/by-path/pci-0000:04:00.0-nvme-1",
			"/dev/input/by-path/pci-0000:00:15.0-platform-i2c_designware.0-event-mouse",
			"/dev/input/mice",
		},
	}, device)
}

func TestDropEphemeralSysfsID(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		sysfsID  string
		expected string
	}{
		"i2c touchpad": {
			sysfsID: "/devices/pci0000:00/0000:00:15.0/i2c_designware.0/i2c-15/i2c-ELAN06E8:00/" +
				"0018:04F3:332E.0004/input/input19",
			expected: "/devices/pci0000:00/0000:00:15.0/i2c_designware.0",
		},
		"usb touchpad": {
			sysfsID:  "/devices/pci0000:00/0000:00:14.0/usb3/3-2/3-2:1.2/0003:3434:0861.0003/input/input10",
			expected: "/devices/pci0000:00/0000:00:14.0/usb3/3-2/3-2:1.2",
		},
		"ps/2 touchpad": {
			sysfsID:  "/devices/platform/i8042/serio1/input/input8",
			expected: "/devices/platform/i8042/serio1",
		},
		"nvme disk": {
			sysfsID:  "/class/block/nvme0n1",
			expected: "/class/block/nvme0n1",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			device := hwinfo.HardwareDevice{SysfsID: tc.sysfsID}
			device.DropEphemeral()

			require.Equal(t, tc.expected, device.SysfsID)
		})
	}
}
