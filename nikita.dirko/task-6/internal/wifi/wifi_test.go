package wifi_test

//go:generate go run github.com/vektra/mockery/v2@v2.53.7 --name=WiFiHandle --dir=. --output=. --outpkg=wifi_test --filename=WiFiHandle_test.go

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	wifisvc "github.com/Alastor20/task-6/internal/wifi"
)

const expectedErrMessage = "getting interfaces: "

var (
	errInterfaces = errors.New("alas")
	//nolint:gochecknoglobals
	testInterfaces = []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
		{Name: "wlan1", HardwareAddr: net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}},
	}
)

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		want       []net.HardwareAddr
		wantErr    error
	}{
		{
			name:       "multiple addresses",
			interfaces: testInterfaces,
			want: []net.HardwareAddr{
				testInterfaces[0].HardwareAddr,
				testInterfaces[1].HardwareAddr,
			},
		},
		{
			name:       "single address",
			interfaces: []*wifi.Interface{testInterfaces[0]},
			want:       []net.HardwareAddr{testInterfaces[0].HardwareAddr},
		},
		{
			name:       "empty result",
			interfaces: []*wifi.Interface{},
			want:       []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			wantErr: errInterfaces,
		},
	}

	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				t.Parallel()

				handle := NewMockWiFiHandle(t)
				handle.EXPECT().Interfaces().Return(test.interfaces, test.wantErr)

				svc := wifisvc.New(handle)
				got, err := svc.GetAddresses()

				if test.wantErr != nil {
					require.ErrorIs(t, err, test.wantErr)
					require.ErrorContains(t, err, expectedErrMessage)
					assert.Nil(t, got)

					return
				}

				require.NoError(t, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		want       []string
		wantErr    error
	}{
		{
			name:       "multiple names",
			interfaces: testInterfaces,
			want:       []string{"wlan0", "wlan1"},
		},
		{
			name:       "single name",
			interfaces: []*wifi.Interface{testInterfaces[0]},
			want:       []string{"wlan0"},
		},
		{
			name:       "empty result",
			interfaces: []*wifi.Interface{},
			want:       []string{},
		},
		{
			name:    "interfaces error",
			wantErr: errInterfaces,
		},
	}

	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				t.Parallel()

				handle := NewMockWiFiHandle(t)
				handle.EXPECT().Interfaces().Return(test.interfaces, test.wantErr)

				svc := wifisvc.New(handle)
				got, err := svc.GetNames()

				if test.wantErr != nil {
					require.ErrorIs(t, err, test.wantErr)
					require.ErrorContains(t, err, expectedErrMessage)
					assert.Nil(t, got)

					return
				}

				require.NoError(t, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}
