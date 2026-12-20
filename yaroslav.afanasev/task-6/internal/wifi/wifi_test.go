package wifi //nolint:testpackage

import (
	"errors"
	"net"
	"testing"

	mdlwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errInterfacesFailed = errors.New("interfaces failed")

func TestNew(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)

	service := New(handle)

	assert.Same(t, handle, service.WiFi)
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	addr1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	addr2 := net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		handle := NewMockWiFiHandle(t)
		handle.EXPECT().
			Interfaces().
			Return([]*mdlwifi.Interface{
				{Name: "eth0", HardwareAddr: addr1},
				{Name: "wlan0", HardwareAddr: addr2},
			}, nil).
			Once()

		got, err := New(handle).GetAddresses()

		require.NoError(t, err)
		assert.Equal(t, []net.HardwareAddr{addr1, addr2}, got)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewMockWiFiHandle(t)
		handle.EXPECT().
			Interfaces().
			Return([]*mdlwifi.Interface{}, nil).
			Once()

		got, err := New(handle).GetAddresses()

		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle := NewMockWiFiHandle(t)
		handle.EXPECT().
			Interfaces().
			Return(nil, errInterfacesFailed).
			Once()

		got, err := New(handle).GetAddresses()

		require.Error(t, err)
		assert.Nil(t, got)
		require.ErrorIs(t, err, errInterfacesFailed)
		assert.Contains(t, err.Error(), "getting interfaces")
	})
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		handle := NewMockWiFiHandle(t)
		handle.EXPECT().
			Interfaces().
			Return([]*mdlwifi.Interface{
				{Name: "eth0"},
				{Name: "wlan0"},
			}, nil).
			Once()

		got, err := New(handle).GetNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"eth0", "wlan0"}, got)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewMockWiFiHandle(t)
		handle.EXPECT().
			Interfaces().
			Return([]*mdlwifi.Interface{}, nil).
			Once()

		got, err := New(handle).GetNames()

		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle := NewMockWiFiHandle(t)
		handle.EXPECT().
			Interfaces().
			Return(nil, errInterfacesFailed).
			Once()

		got, err := New(handle).GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		require.ErrorIs(t, err, errInterfacesFailed)
		assert.Contains(t, err.Error(), "getting interfaces")
	})
}
