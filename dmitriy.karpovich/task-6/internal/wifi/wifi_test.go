package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	wifiService "github.com/voyadger01/task-6/internal/wifi"
)

//go:generate go run github.com/vektra/mockery/v2@v2.53.7 --name=WiFiHandle --dir=. --output=. --outpkg=wifi_test --filename=WiFiHandle_test.go

const (
	expectedFirstInterfaceName  = "wlan0"
	expectedSecondInterfaceName = "wlan1"
	expectedInterfacesErrorText = "getting interfaces: interfaces unavailable"
)

var errInterfacesUnavailable = errors.New("interfaces unavailable")

func helperExpectedHardwareAddresses() []net.HardwareAddr {
	return []net.HardwareAddr{
		{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
		{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
	}
}

func helperExpectedInterfaceNames() []string {
	return []string{
		expectedFirstInterfaceName,
		expectedSecondInterfaceName,
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockHandle := NewWiFiHandle(t)
	service := wifiService.New(mockHandle)

	require.Same(t, mockHandle, service.WiFi)
}

func TestGetAddressesReturnsHardwareAddresses(t *testing.T) {
	t.Parallel()

	expectedHardwareAddresses := helperExpectedHardwareAddresses()
	mockHandle := NewWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface{
		helperNewInterface(t, expectedFirstInterfaceName, expectedHardwareAddresses[0]),
		helperNewInterface(t, expectedSecondInterfaceName, expectedHardwareAddresses[1]),
	}, nil).Once()

	service := wifiService.New(mockHandle)
	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, expectedHardwareAddresses, addresses)
}

func TestGetAddressesReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	mockHandle := NewWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), nil).Once()

	service := wifiService.New(mockHandle)
	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addresses)
}

func TestGetAddressesReturnsWrappedError(t *testing.T) {
	t.Parallel()

	mockHandle := NewWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), errInterfacesUnavailable).Once()

	service := wifiService.New(mockHandle)
	addresses, err := service.GetAddresses()

	require.EqualError(t, err, expectedInterfacesErrorText)
	require.Nil(t, addresses)
}

func TestGetNamesReturnsInterfaceNames(t *testing.T) {
	t.Parallel()

	mockHandle := NewWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface{
		helperNewInterface(t, expectedFirstInterfaceName, nil),
		helperNewInterface(t, expectedSecondInterfaceName, nil),
	}, nil).Once()

	service := wifiService.New(mockHandle)
	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, helperExpectedInterfaceNames(), names)
}

func TestGetNamesReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	mockHandle := NewWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), nil).Once()

	service := wifiService.New(mockHandle)
	names, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
}

func TestGetNamesReturnsWrappedError(t *testing.T) {
	t.Parallel()

	mockHandle := NewWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), errInterfacesUnavailable).Once()

	service := wifiService.New(mockHandle)
	names, err := service.GetNames()

	require.EqualError(t, err, expectedInterfacesErrorText)
	require.Nil(t, names)
}

func helperNewInterface(t *testing.T, name string, hardwareAddr net.HardwareAddr) *wifi.Interface {
	t.Helper()

	return &wifi.Interface{
		Index:        0,
		Name:         name,
		HardwareAddr: hardwareAddr,
		PHY:          0,
		Device:       0,
		Type:         0,
		Frequency:    0,
	}
}
