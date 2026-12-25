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
			"/dev/input/by-id/usb-Vendor_Keyboard_0123456789-event-kbd",
			"/dev/sda",
			"enx001122334455",
		},
	}

	device.ScrubSerials()

	require.Equal(t, hwinfo.HardwareDevice{
		Model: "Samsung SSD 970",
		UnixDeviceNames: []string{
			"/dev/disk/by-path/pci-0000:00:1f.2-ata-1",
			"/dev/sda",
			"enx001122334455",
		},
	}, device)
}
