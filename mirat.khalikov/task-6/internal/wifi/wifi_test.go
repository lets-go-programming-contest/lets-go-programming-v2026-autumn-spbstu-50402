package wifi_test

import (
	"errors"
	"net"
	"task-6/internal/wifi"
	"testing"

	mdlwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --name WiFiHandle --dir . --testonly --with-expecter --outpkg wifi_test --filename WiFiHandle_test.go --output .

var errAccessDenied = errors.New("access denied")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}

	tests := []struct {
		name       string
		interfaces []*mdlwifi.Interface
		err        error
		want       []net.HardwareAddr
	}{
		{
			name: "returns addresses in interface order",
			interfaces: []*mdlwifi.Interface{
				{HardwareAddr: second},
				{HardwareAddr: first},
			},
			want: []net.HardwareAddr{second, first},
		},
		{
			name:       "no interfaces",
			interfaces: []*mdlwifi.Interface{},
			want:       []net.HardwareAddr{},
		},
		{
			name: "interfaces error",
			err:  errAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(tt.interfaces, tt.err).Once()

			addresses, err := wifi.New(handle).GetAddresses()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.ErrorContains(t, err, "getting interfaces: ")
				assert.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, addresses)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdlwifi.Interface
		err        error
		want       []string
	}{
		{
			name: "returns names in interface order",
			interfaces: []*mdlwifi.Interface{
				{Name: "wlan1"},
				{Name: "wlan0"},
			},
			want: []string{"wlan1", "wlan0"},
		},
		{
			name:       "no interfaces",
			interfaces: []*mdlwifi.Interface{},
			want:       []string{},
		},
		{
			name: "interfaces error",
			err:  errAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(tt.interfaces, tt.err).Once()

			names, err := wifi.New(handle).GetNames()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.ErrorContains(t, err, "getting interfaces: ")
				assert.Nil(t, names)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, names)
		})
	}
}
