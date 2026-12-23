package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdlwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"task-6/internal/wifi"
)

//go:generate mockery --name WiFiHandle --dir . --testonly --with-expecter --outpkg wifi_test --filename WiFiHandle_test.go --output .

func TestGetAddresses(t *testing.T) {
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
			err:  errors.New("access denied"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handle := NewWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(tt.interfaces, tt.err).Once()

			addresses, err := wifi.New(handle).GetAddresses()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				assert.ErrorContains(t, err, "getting interfaces: ")
				assert.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, addresses)
		})
	}
}

func TestGetNames(t *testing.T) {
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
			err:  errors.New("access denied"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handle := NewWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(tt.interfaces, tt.err).Once()

			names, err := wifi.New(handle).GetNames()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				assert.ErrorContains(t, err, "getting interfaces: ")
				assert.Nil(t, names)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, names)
		})
	}
}
