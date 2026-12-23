//go:generate mockery --name WiFiHandle --dir . --testonly --with-expecter --outpkg wifi_test --filename WiFiHandle_test.go --output .

package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdlwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Jaroslaw-super1/task-6/internal/wifi"
)

var errInterfacesFailed = errors.New("interfaces failed")

func TestNew(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)

	service := wifi.New(handle)

	assert.Same(t, handle, service.WiFi)
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	addr1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	addr2 := net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}

	tests := []struct {
		name       string
		setup      func(handle *WiFiHandle)
		wantAddrs  []net.HardwareAddr
		wantEmpty  bool
		wantErr    error
		wantErrMsg string
	}{
		{
			name: "success",
			setup: func(h *WiFiHandle) {
				h.EXPECT().Interfaces().Return([]*mdlwifi.Interface{
					{Name: "eth0", HardwareAddr: addr1},
					{Name: "wlan0", HardwareAddr: addr2},
				}, nil).Once()
			},
			wantAddrs: []net.HardwareAddr{addr1, addr2},
		},
		{
			name: "empty interfaces",
			setup: func(h *WiFiHandle) {
				h.EXPECT().Interfaces().Return([]*mdlwifi.Interface{}, nil).Once()
			},
			wantEmpty: true,
		},
		{
			name: "interfaces error",
			setup: func(h *WiFiHandle) {
				h.EXPECT().Interfaces().Return(nil, errInterfacesFailed).Once()
			},
			wantErr:    errInterfacesFailed,
			wantErrMsg: "getting interfaces",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			tt.setup(handle)

			got, err := wifi.New(handle).GetAddresses()

			switch {
			case tt.wantErr != nil:
				assert.Nil(t, got)
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantErrMsg != "":
				assert.Nil(t, got)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantEmpty:
				require.NoError(t, err)
				assert.Empty(t, got)
			default:
				require.NoError(t, err)
				assert.Equal(t, tt.wantAddrs, got)
			}
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		setup      func(handle *WiFiHandle)
		wantNames  []string
		wantEmpty  bool
		wantErr    error
		wantErrMsg string
	}{
		{
			name: "success",
			setup: func(h *WiFiHandle) {
				h.EXPECT().Interfaces().Return([]*mdlwifi.Interface{
					{Name: "eth0"},
					{Name: "wlan0"},
				}, nil).Once()
			},
			wantNames: []string{"eth0", "wlan0"},
		},
		{
			name: "empty interfaces",
			setup: func(h *WiFiHandle) {
				h.EXPECT().Interfaces().Return([]*mdlwifi.Interface{}, nil).Once()
			},
			wantEmpty: true,
		},
		{
			name: "interfaces error",
			setup: func(h *WiFiHandle) {
				h.EXPECT().Interfaces().Return(nil, errInterfacesFailed).Once()
			},
			wantErr:    errInterfacesFailed,
			wantErrMsg: "getting interfaces",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			tt.setup(handle)

			got, err := wifi.New(handle).GetNames()

			switch {
			case tt.wantErr != nil:
				assert.Nil(t, got)
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantErrMsg != "":
				assert.Nil(t, got)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantEmpty:
				require.NoError(t, err)
				assert.Empty(t, got)
			default:
				require.NoError(t, err)
				assert.Equal(t, tt.wantNames, got)
			}
		})
	}
}
