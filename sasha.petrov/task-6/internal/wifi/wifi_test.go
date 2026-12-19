package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifiService "github.com/Sp0146001/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfacesUnavailable = errors.New("interfaces unavailable")

//go:generate mockery --name WiFiHandle --dir . --output . --outpkg wifi_test --filename WiFiHandle_test.go

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	firstAddress := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddress := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	interfacesError := errInterfacesUnavailable

	testCases := []struct {
		name          string
		interfaces    []*mdwifi.Interface
		interfacesErr error
		wantAddresses []net.HardwareAddr
		wantError     error
	}{
		{
			name: "returns hardware addresses",
			interfaces: []*mdwifi.Interface{
				{HardwareAddr: firstAddress},
				{HardwareAddr: secondAddress},
			},
			wantAddresses: []net.HardwareAddr{firstAddress, secondAddress},
		},
		{
			name:          "returns an empty slice when no interfaces exist",
			interfaces:    []*mdwifi.Interface{},
			wantAddresses: []net.HardwareAddr{},
		},
		{
			name:          "propagates interface lookup error",
			interfacesErr: interfacesError,
			wantError:     interfacesError,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(testCase.interfaces, testCase.interfacesErr).Once()

			addresses, err := wifiService.New(mockHandle).GetAddresses()

			if testCase.wantError != nil {
				require.ErrorIs(t, err, testCase.wantError)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantAddresses, addresses)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	interfacesError := errInterfacesUnavailable

	testCases := []struct {
		name          string
		interfaces    []*mdwifi.Interface
		interfacesErr error
		wantNames     []string
		wantError     error
	}{
		{
			name: "returns interface names",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:       "returns an empty slice when no interfaces exist",
			interfaces: []*mdwifi.Interface{},
			wantNames:  []string{},
		},
		{
			name:          "propagates interface lookup error",
			interfacesErr: interfacesError,
			wantError:     interfacesError,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(testCase.interfaces, testCase.interfacesErr).Once()

			names, err := wifiService.New(mockHandle).GetNames()

			if testCase.wantError != nil {
				require.ErrorIs(t, err, testCase.wantError)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantNames, names)
		})
	}
}
