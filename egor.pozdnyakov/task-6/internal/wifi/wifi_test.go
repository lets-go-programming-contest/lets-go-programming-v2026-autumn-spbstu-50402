package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/R0me0Star/task-6/internal/wifi"
	mdlayher "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces failure")

//nolint:gochecknoglobals
var testInterfaces = []*mdlayher.Interface{
	{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
	{Name: "wlan1", HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
}

func newService(t *testing.T, interfaces []*mdlayher.Interface, err error) wifi.WiFiService {
	t.Helper()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, err).Once()

	return wifi.New(handle)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("several interfaces", func(t *testing.T) {
		t.Parallel()

		addrs, err := newService(t, testInterfaces, nil).GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{
			{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
			{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
		}, addrs)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		addrs, err := newService(t, nil, nil).GetAddresses()
		require.NoError(t, err)
		require.Empty(t, addrs)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		addrs, err := newService(t, nil, errInterfaces).GetAddresses()
		require.ErrorIs(t, err, errInterfaces)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, addrs)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("several interfaces", func(t *testing.T) {
		t.Parallel()

		names, err := newService(t, testInterfaces, nil).GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		names, err := newService(t, nil, nil).GetNames()
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		names, err := newService(t, nil, errInterfaces).GetNames()
		require.ErrorIs(t, err, errInterfaces)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, names)
	})
}
