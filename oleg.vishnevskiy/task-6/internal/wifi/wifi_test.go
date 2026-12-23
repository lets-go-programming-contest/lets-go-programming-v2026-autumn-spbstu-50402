package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifimd "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/voleg904/task-6/internal/wifi"
)

const (
	nameWlan0 = "wlan0"
	nameEth0  = "eth0"
)

var errInterfaceFailed = errors.New("interface failed")

type getAddressesTest struct {
	name       string
	interfaces []*wifimd.Interface
	ifaceErr   error
	need       []net.HardwareAddr
	needErr    string
}

type getNamesTest struct {
	name       string
	interfaces []*wifimd.Interface
	ifaceErr   error
	need       []string
	needErr    string
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	cases := []getAddressesTest{
		{
			name: "multiple interfaces",
			interfaces: []*wifimd.Interface{
				{HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
				{HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
			},
			need: []net.HardwareAddr{
				{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifimd.Interface{},
			need:       []net.HardwareAddr{},
		},
		{
			name:     "error from Interfaces()",
			ifaceErr: errInterfaceFailed,
			needErr:  "getting interfaces: interface failed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			if tc.ifaceErr != nil {
				mockHandle.On("Interfaces").Return(nil, tc.ifaceErr).Once()
			} else {
				mockHandle.On("Interfaces").Return(tc.interfaces, nil).Once()
			}

			svc := wifi.New(mockHandle)
			got, err := svc.GetAddresses()

			if tc.needErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.needErr)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.need, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []getNamesTest{
		{
			name: "multiple interfaces",
			interfaces: []*wifimd.Interface{
				{Name: nameWlan0},
				{Name: nameEth0},
			},
			need: []string{nameWlan0, nameEth0},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifimd.Interface{},
			need:       []string{},
		},
		{
			name:     "error from Interfaces()",
			ifaceErr: errInterfaceFailed,
			needErr:  "getting interfaces: interface failed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			if tc.ifaceErr != nil {
				mockHandle.On("Interfaces").Return(nil, tc.ifaceErr).Once()
			} else {
				mockHandle.On("Interfaces").Return(tc.interfaces, nil).Once()
			}

			svc := wifi.New(mockHandle)
			got, err := svc.GetNames()

			if tc.needErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.needErr)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.need, got)
		})
	}
}
