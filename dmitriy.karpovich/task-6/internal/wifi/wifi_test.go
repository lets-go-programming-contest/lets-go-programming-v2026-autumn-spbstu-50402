package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	wifiService "github.com/voyadger01/task-6/internal/wifi"
)

const (
	firstInterfaceName  = "wlan0"
	secondInterfaceName = "wlan1"
	interfacesErrMsg    = "interfaces unavailable"
	interfacesErrPrefix = "getting interfaces"
)

var errInterfacesUnavailable = errors.New(interfacesErrMsg)

func TestNew(t *testing.T) {
	t.Parallel()

	mockHandle := NewMockWiFiHandle(t)
	service := wifiService.New(mockHandle)

	require.Same(t, mockHandle, service.WiFi)
}

func TestGetAddressesReturnsHardwareAddresses(t *testing.T) {
	t.Parallel()

	firstAddress := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddress := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	mockHandle := NewMockWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface{
		newInterface(firstInterfaceName, firstAddress),
		newInterface(secondInterfaceName, secondAddress),
	}, nil).Once()

	service := wifiService.New(mockHandle)
	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{firstAddress, secondAddress}, addresses)
}

func TestGetAddressesReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	mockHandle := NewMockWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), nil).Once()

	service := wifiService.New(mockHandle)
	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.NotNil(t, addresses)
	require.Empty(t, addresses)
}

func TestGetAddressesReturnsWrappedError(t *testing.T) {
	t.Parallel()

	mockHandle := NewMockWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), errInterfacesUnavailable).Once()

	service := wifiService.New(mockHandle)
	addresses, err := service.GetAddresses()

	require.ErrorIs(t, err, errInterfacesUnavailable)
	require.ErrorContains(t, err, interfacesErrPrefix)
	require.Nil(t, addresses)
}

func TestGetNamesReturnsInterfaceNames(t *testing.T) {
	t.Parallel()

	mockHandle := NewMockWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface{
		newInterface(firstInterfaceName, nil),
		newInterface(secondInterfaceName, nil),
	}, nil).Once()

	service := wifiService.New(mockHandle)
	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{firstInterfaceName, secondInterfaceName}, names)
}

func TestGetNamesReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	mockHandle := NewMockWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), nil).Once()

	service := wifiService.New(mockHandle)
	names, err := service.GetNames()

	require.NoError(t, err)
	require.NotNil(t, names)
	require.Empty(t, names)
}

func TestGetNamesReturnsWrappedError(t *testing.T) {
	t.Parallel()

	mockHandle := NewMockWiFiHandle(t)
	mockHandle.On("Interfaces").Return([]*wifi.Interface(nil), errInterfacesUnavailable).Once()

	service := wifiService.New(mockHandle)
	names, err := service.GetNames()

	require.ErrorIs(t, err, errInterfacesUnavailable)
	require.ErrorContains(t, err, interfacesErrPrefix)
	require.Nil(t, names)
}

func newInterface(name string, hardwareAddr net.HardwareAddr) *wifi.Interface {
	var iface wifi.Interface

	iface.Name = name
	iface.HardwareAddr = hardwareAddr

	return &iface
}
