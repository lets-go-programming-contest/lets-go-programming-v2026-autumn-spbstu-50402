package wifi_test

import (
	"fmt"
	"net"
	"testing"

	mywifi "github.com/Pilipchenok/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

type wifiAddrsTestCase struct {
	name        string
	addrs       []string
	expectedErr error
}

type wifiNamesTestCase struct {
	name        string
	names       []string
	expectedErr error
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockWiFi := NewWiFiHandle(t)
	service := mywifi.New(mockWiFi)

	require.Equal(t, mockWiFi, service.WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetAddresses() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(
				helperMockInterfacesByAddrs(t, testCase.addrs),
				testCase.expectedErr,
			).Once()

			service := mywifi.New(mockWiFi)
			actualAddrs, err := service.GetAddresses()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, helperParseMACs(t, testCase.addrs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(
				helperMockInterfacesByNames(testCase.names),
				testCase.expectedErr,
			).Once()

			service := mywifi.New(mockWiFi)
			actualNames, err := service.GetNames()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.names, actualNames)
		})
	}
}

func testAddrs() []string {
	return []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"}
}

func testNames() []string {
	return []string{"wlan0", "wlan1"}
}

func casesGetAddresses() []wifiAddrsTestCase {
	return []wifiAddrsTestCase{
		{
			name:        "returns addresses",
			addrs:       testAddrs(),
			expectedErr: nil,
		},
		{
			name:        "returns empty slice",
			addrs:       []string{},
			expectedErr: nil,
		},
		{
			name:        "interfaces error",
			addrs:       nil,
			expectedErr: net.ErrClosed,
		},
	}
}

func casesGetNames() []wifiNamesTestCase {
	return []wifiNamesTestCase{
		{
			name:        "returns names",
			names:       testNames(),
			expectedErr: nil,
		},
		{
			name:        "returns empty slice",
			names:       []string{},
			expectedErr: nil,
		},
		{
			name:        "interfaces error",
			names:       nil,
			expectedErr: net.ErrClosed,
		},
	}
}

func helperMockInterfacesByAddrs(t *testing.T, addrs []string) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for idx, addrStr := range addrs {
		interfaces = append(interfaces, &wifi.Interface{
			Index:        idx + 1,
			Name:         fmt.Sprintf("wlan%d", idx),
			HardwareAddr: helperParseMAC(t, addrStr),
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    0,
		})
	}

	return interfaces
}

func helperMockInterfacesByNames(names []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(names))

	for idx, name := range names {
		interfaces = append(interfaces, &wifi.Interface{
			Index:        idx + 1,
			Name:         name,
			HardwareAddr: nil,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    0,
		})
	}

	return interfaces
}

func helperParseMACs(t *testing.T, macStrings []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(macStrings))

	for _, macStr := range macStrings {
		addrs = append(addrs, helperParseMAC(t, macStr))
	}

	return addrs
}

func helperParseMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return hwAddr
}
