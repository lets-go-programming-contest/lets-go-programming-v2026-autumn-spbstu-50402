package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/InsafM1/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

//nolint:gochecknoglobals // static error for tests
var errExpected = errors.New("expected error")

//nolint:gochecknoglobals // test cases table
var testTable = []rowTestSysInfo{
	{
		addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
	},
	{
		errExpected: errExpected,
	},
}

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	for _, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := wifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualAddrs, err := wifiService.GetAddresses()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseMACs(row.addrs), actualAddrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	for _, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := wifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			names, err := wifiService.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, expectedNames(row.addrs), names)
		})
	}
}

func mockIfaces(addrs []string) []*mdwifi.Interface {
	interfaces := make([]*mdwifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &mdwifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func expectedNames(addrs []string) []string {
	names := make([]string, 0, len(addrs))

	for i, addrStr := range addrs {
		if parseMAC(addrStr) == nil {
			continue
		}

		name := fmt.Sprintf("eth%d", i+1)
		names = append(names, name)
	}

	return names
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
