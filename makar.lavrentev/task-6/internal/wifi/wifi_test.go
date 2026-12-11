package wifi_test

import (
	"fmt"
	"net"
	"testing"

	mywifi "github.com/Pilipchenok/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

func TestNew(t *testing.T) {
	t.Parallel()

	mockWiFi := NewWiFiHandle(t)
	service := mywifi.New(mockWiFi)

	require.Equal(t, mockWiFi, service.WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		addrs       []string
		expectedErr error
	}{
		{
			name:        "returns addresses",
			addrs:       []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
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

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(
				mockInterfacesByAddrs(t, testCase.addrs),
				testCase.expectedErr,
			).Once()

			service := mywifi.New(mockWiFi)
			actualAddrs, err := service.GetAddresses()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseMACs(t, testCase.addrs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		names       []string
		expectedErr error
	}{
		{
			name:        "returns names",
			names:       []string{"wlan0", "wlan1"},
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

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(
				mockInterfacesByNames(testCase.names),
				testCase.expectedErr,
			).Once()

			service := mywifi.New(mockWiFi)
			actualNames, err := service.GetNames()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.names, actualNames)
		})
	}
}

func mockInterfacesByAddrs(t *testing.T, addrs []string) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for idx, addrStr := range addrs {
		interfaces = append(interfaces, &wifi.Interface{
			Index:        idx + 1,
			Name:         fmt.Sprintf("wlan%d", idx),
			HardwareAddr: parseMAC(t, addrStr),
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    0,
		})
	}

	return interfaces
}

func mockInterfacesByNames(names []string) []*wifi.Interface {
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

func parseMACs(t *testing.T, macStrings []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(macStrings))

	for _, macStr := range macStrings {
		addrs = append(addrs, parseMAC(t, macStr))
	}

	return addrs
}

func parseMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return hwAddr
}
