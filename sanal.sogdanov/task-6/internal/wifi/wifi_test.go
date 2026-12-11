package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/KuzRK/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

var errListInterfaces = errors.New("failed to list interfaces")

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}
	second := net.HardwareAddr{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}

	testWiFiInterfaces(t, wifi.WiFiService.GetAddresses,
		[]*mdwifi.Interface{
			{Name: "Dima", HardwareAddr: first},
			{Name: "Egor", HardwareAddr: second},
		},
		[]net.HardwareAddr{first, second},
	)
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	testWiFiInterfaces(t, wifi.WiFiService.GetNames,
		[]*mdwifi.Interface{{Name: "Dima"}, {Name: "Egor"}, {Name: "Anna"}},
		[]string{"Dima", "Egor", "Anna"},
	)
}

func testWiFiInterfaces[T any](
	t *testing.T,
	call func(wifi.WiFiService) ([]T, error),
	interfaces []*mdwifi.Interface,
	wantItems []T,
) {
	t.Helper()

	cases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		sourceErr  error
		want       []T
	}{
		{name: "success", interfaces: interfaces, sourceErr: nil, want: wantItems},
		{name: "empty result", interfaces: nil, sourceErr: nil, want: []T{}},
		{name: "interface error", interfaces: nil, sourceErr: errListInterfaces, want: nil},
	}

	for index := range cases {
		tc := cases[index]
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.sourceErr).Once()

			got, err := call(wifi.New(handle))
			if !errors.Is(err, tc.sourceErr) {
				t.Fatalf("error = %v, want %v", err, tc.sourceErr)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("result = %#v, want %#v", got, tc.want)
			}
		})
	}
}
