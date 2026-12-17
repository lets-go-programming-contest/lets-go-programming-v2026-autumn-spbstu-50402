package wifi_test

import (
	"errors"
	"net"
	"testing"

	service "github.com/L1sa620/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate go run github.com/vektra/mockery/v2@v2.53.5 --name WiFiHandle --outpkg wifi_test --testonly --output .

var errInterfaces = errors.New("interfaces unavailable")

func TestWiFiService(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		names      []string
		addresses  []net.HardwareAddr
	}{
		{
			name: "multiple interfaces in driver order",
			interfaces: []*wifi.Interface{
				{Name: "wlan1", HardwareAddr: second},
				{Name: "wlan0", HardwareAddr: first},
			},
			names:     []string{"wlan1", "wlan0"},
			addresses: []net.HardwareAddr{second, first},
		},
		{name: "no interfaces", names: []string{}, addresses: []net.HardwareAddr{}},
		{name: "driver error", err: errInterfaces},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err).Twice()
			client := service.New(handle)

			names, nameErr := client.GetNames()
			addresses, addrErr := client.GetAddresses()

			if tt.err != nil {
				require.ErrorIs(t, nameErr, tt.err)
				require.ErrorIs(t, addrErr, tt.err)
				require.ErrorContains(t, nameErr, "getting interfaces:")
				require.ErrorContains(t, addrErr, "getting interfaces:")
			} else {
				require.NoError(t, nameErr)
				require.NoError(t, addrErr)
			}

			require.Equal(t, tt.names, names)
			require.Equal(t, tt.addresses, addresses)
		})
	}
}
