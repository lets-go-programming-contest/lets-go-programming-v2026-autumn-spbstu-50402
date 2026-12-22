package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "task-6/internal/wifi"
)

var errExpected = errors.New("expected error")

func makeInterfaces(t *testing.T) []*wifi.Interface {
	t.Helper()

	firstAddress, err := net.ParseMAC("11:22:33:00:99:88")
	require.NoError(t, err)

	secondAddress, err := net.ParseMAC("88:99:00:33:22:11")
	require.NoError(t, err)

	return []*wifi.Interface{
		{
			Index:        1,
			Name:         "inter0",
			HardwareAddr: firstAddress,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    0,
		},
		{
			Index:        2,
			Name:         "inter1",
			HardwareAddr: secondAddress,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    0,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	interfaces := makeInterfaces(t)

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []net.HardwareAddr
		errExpected error
	}{
		{
			name:       "success",
			interfaces: interfaces,
			expected: []net.HardwareAddr{
				interfaces[0].HardwareAddr,
				interfaces[1].HardwareAddr,
			},
			errExpected: nil,
		},
		{
			name:        "empty",
			interfaces:  nil,
			expected:    []net.HardwareAddr{},
			errExpected: nil,
		},
		{
			name:        "error",
			interfaces:  nil,
			expected:    nil,
			errExpected: errExpected,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)

			mockWifi.On("Interfaces").
				Return(testCase.interfaces, testCase.errExpected).
				Once()

			service := myWifi.New(mockWifi)
			result, err := service.GetAddresses()

			if testCase.errExpected != nil {
				require.ErrorIs(t, err, testCase.errExpected)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.expected, result)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	interfaces := makeInterfaces(t)

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []string
		errExpected error
	}{
		{
			name:        "success",
			interfaces:  interfaces,
			expected:    []string{"inter0", "inter1"},
			errExpected: nil,
		},
		{
			name:        "empty",
			interfaces:  nil,
			expected:    []string{},
			errExpected: nil,
		},
		{
			name:        "error",
			interfaces:  nil,
			expected:    nil,
			errExpected: errExpected,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)

			mockWifi.On("Interfaces").
				Return(testCase.interfaces, testCase.errExpected).
				Once()

			service := myWifi.New(mockWifi)
			result, err := service.GetNames()

			if testCase.errExpected != nil {
				require.ErrorIs(t, err, testCase.errExpected)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.expected, result)
		})
	}
}
