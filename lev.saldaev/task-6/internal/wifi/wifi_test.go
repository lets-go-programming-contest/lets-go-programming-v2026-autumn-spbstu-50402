package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "example_mock/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces error")

type wifiTestCase struct {
	name          string
	interfaces    []*wifi.Interface
	errExpected   error
	wantAddresses []net.HardwareAddr
	wantNames     []string
}

func wifiTestCases() []wifiTestCase {
	testInterfaces := []*wifi.Interface{
		{
			Index:        1,
			Name:         "wlan0",
			HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
		},
		{
			Index:        2,
			Name:         "wlan1",
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
		},
	}
	testAddresses := []net.HardwareAddr{
		testInterfaces[0].HardwareAddr,
		testInterfaces[1].HardwareAddr,
	}
	testNames := []string{"wlan0", "wlan1"}

	return []wifiTestCase{
		{
			name:          "success",
			interfaces:    testInterfaces,
			wantAddresses: testAddresses,
			wantNames:     testNames,
		},
		{
			name:          "empty interfaces",
			interfaces:    []*wifi.Interface{},
			wantAddresses: []net.HardwareAddr{},
			wantNames:     []string{},
		},
		{
			name:        "interfaces error",
			errExpected: errInterfaces,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, tc := range wifiTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			mockWifi.On("Interfaces").
				Return(tc.interfaces, tc.errExpected).
				Once()

			service := myWifi.New(mockWifi)
			got, err := service.GetAddresses()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.wantAddresses, got)
			}

			mockWifi.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range wifiTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			mockWifi.On("Interfaces").
				Return(tc.interfaces, tc.errExpected).
				Once()

			service := myWifi.New(mockWifi)
			got, err := service.GetNames()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.wantNames, got)
			}

			mockWifi.AssertExpectations(t)
		})
	}
}
