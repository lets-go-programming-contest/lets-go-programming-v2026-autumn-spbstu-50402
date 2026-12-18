package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/KuzRK/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate go run github.com/vektra/mockery/v2@v2.43.2 --name WiFiHandle --outpkg wifi_test --output . --filename WiFiHandle_test.go --structname MockWiFiHandle

var errListInterfaces = errors.New("failed to list interfaces")

type getAddressesCase struct {
	name       string
	interfaces []*mdwifi.Interface
	sourceErr  error
	want       []net.HardwareAddr
}

func casesGetAddresses() []getAddressesCase {
	return []getAddressesCase{
		{
			name: "with interfaces",
			interfaces: []*mdwifi.Interface{
				{Name: "Dima", HardwareAddr: net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}},
				{Name: "Egor", HardwareAddr: net.HardwareAddr{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}},
			},
			want: []net.HardwareAddr{
				{0x02, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee},
			},
		},
		{
			name: "empty result",
			want: []net.HardwareAddr{},
		},
		{
			name:      "interface error",
			sourceErr: errListInterfaces,
		},
	}
}

type getNamesCase struct {
	name       string
	interfaces []*mdwifi.Interface
	sourceErr  error
	want       []string
}

func casesGetNames() []getNamesCase {
	return []getNamesCase{
		{
			name: "with interfaces",
			interfaces: []*mdwifi.Interface{
				{Name: "Dima"},
				{Name: "Egor"},
				{Name: "Anna"},
			},
			want: []string{"Dima", "Egor", "Anna"},
		},
		{
			name: "empty result",
			want: []string{},
		},
		{
			name:      "interface error",
			sourceErr: errListInterfaces,
		},
	}
}

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	for _, tc := range casesGetAddresses() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.sourceErr).Once()

			got, err := wifi.New(handle).GetAddresses()

			require.ErrorIs(t, err, tc.sourceErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range casesGetNames() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.sourceErr).Once()

			got, err := wifi.New(handle).GetNames()

			require.ErrorIs(t, err, tc.sourceErr)
			require.Equal(t, tc.want, got)
		})
	}
}
