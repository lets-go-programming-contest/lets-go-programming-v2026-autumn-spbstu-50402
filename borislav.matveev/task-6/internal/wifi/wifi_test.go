package wifi_test

import (
	"errors"
	"net"
	"testing"

	service "github.com/L1sa620/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --name WiFiHandle --outpkg wifi_test --testonly --output .

var errInterfaces = errors.New("interfaces unavailable")

type interfaceCase struct {
	name       string
	interfaces []*wifi.Interface
	err        error
	names      []string
	addresses  []net.HardwareAddr
}

func helperMACs() [2]net.HardwareAddr {
	return [2]net.HardwareAddr{
		{0x02, 0, 0, 0, 0, 1},
		{0x02, 0, 0, 0, 0, 2},
	}
}

func casesWiFi() []interfaceCase {
	macs := helperMACs()
	first, second := macs[0], macs[1]

	return []interfaceCase{
		{
			name: "multiple interfaces in driver order",
			interfaces: []*wifi.Interface{
				{Name: "wlan1", HardwareAddr: second},
				{Name: "wlan0", HardwareAddr: first},
			},
			names:     []string{"wlan1", "wlan0"},
			addresses: []net.HardwareAddr{second, first},
		},
		{
			name: "missing fields keep their positions",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{HardwareAddr: first},
				{Name: "wlan2", HardwareAddr: second},
			},
			names:     []string{"wlan0", "", "wlan2"},
			addresses: []net.HardwareAddr{nil, first, second},
		},
		{
			name: "duplicate values are preserved",
			interfaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: first},
				{Name: "wlan0", HardwareAddr: second},
				{Name: "wlan1", HardwareAddr: first},
			},
			names:     []string{"wlan0", "wlan0", "wlan1"},
			addresses: []net.HardwareAddr{first, second, first},
		},
		{name: "no interfaces", names: []string{}, addresses: []net.HardwareAddr{}},
		{name: "driver error", err: errInterfaces},
		{
			name:       "discard partial results on driver error",
			interfaces: []*wifi.Interface{{Name: "wlan0", HardwareAddr: first}},
			err:        errInterfaces,
		},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	client := service.New(handle)
	require.Same(t, handle, client.WiFi)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tt := range casesWiFi() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err).Once()
			client := service.New(handle)

			names, err := client.GetNames()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.ErrorContains(t, err, "getting interfaces:")
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.names, names)
		})
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, tt := range casesWiFi() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err).Once()
			client := service.New(handle)

			addresses, err := client.GetAddresses()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.ErrorContains(t, err, "getting interfaces:")
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.addresses, addresses)
		})
	}
}

func TestGetNamesRefreshesInterfaces(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{{Name: "wlan0"}}, nil).Once()
	handle.On("Interfaces").Return([]*wifi.Interface{{Name: "wlan1"}}, nil).Once()
	client := service.New(handle)

	before, err := client.GetNames()
	require.NoError(t, err)

	after, err := client.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0"}, before)
	require.Equal(t, []string{"wlan1"}, after)
}

func TestGetAddressesRecoversAfterDriverError(t *testing.T) {
	t.Parallel()

	addr := helperMACs()[0]
	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errInterfaces).Once()
	handle.On("Interfaces").Return([]*wifi.Interface{{HardwareAddr: addr}}, nil).Once()
	client := service.New(handle)

	addresses, err := client.GetAddresses()
	require.ErrorIs(t, err, errInterfaces)
	require.Nil(t, addresses)

	addresses, err = client.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{addr}, addresses)
}
