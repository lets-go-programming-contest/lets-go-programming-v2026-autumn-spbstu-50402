package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "github.com/lets-go-programming-contest/lets-go-programming-v2026-autumn-spbstu-50402/leonid.chernikov/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errExpected = errors.New("expected error")

//nolint:gochecknoglobals // Table of test cases.
var casesGetAddresses = []struct {
	name          string
	mockOnFunc    func(mockWifi *WiFiHandle)
	expected      []net.HardwareAddr
	expectedError error
}{
	{
		name: "success",
		mockOnFunc: func(mockWifi *WiFiHandle) {
			var first, second wifi.Interface

			first.HardwareAddr = net.HardwareAddr{
				0x11, 0x22, 0x33, 0x00, 0x99, 0x88,
			}
			second.HardwareAddr = net.HardwareAddr{
				0x88, 0x99, 0x00, 0x33, 0x22, 0x11,
			}

			mockWifi.On("Interfaces").
				Return([]*wifi.Interface{&first, &second}, nil).
				Once()
		},
		expected: []net.HardwareAddr{
			{0x11, 0x22, 0x33, 0x00, 0x99, 0x88},
			{0x88, 0x99, 0x00, 0x33, 0x22, 0x11},
		},
		expectedError: nil,
	},
	{
		name: "empty",
		mockOnFunc: func(mockWifi *WiFiHandle) {
			mockWifi.On("Interfaces").
				Return(nil, nil).
				Once()
		},
		expected:      []net.HardwareAddr{},
		expectedError: nil,
	},
	{
		name: "error",
		mockOnFunc: func(mockWifi *WiFiHandle) {
			mockWifi.On("Interfaces").
				Return(nil, errExpected).
				Once()
		},
		expected:      nil,
		expectedError: errExpected,
	},
}

//nolint:gochecknoglobals // Table of test cases.
var casesGetNames = []struct {
	name          string
	mockOnFunc    func(mockWifi *WiFiHandle)
	expected      []string
	expectedError error
}{
	{
		name: "success",
		mockOnFunc: func(mockWifi *WiFiHandle) {
			var first, second wifi.Interface

			first.Name = "inter0"
			second.Name = "inter1"

			mockWifi.On("Interfaces").
				Return([]*wifi.Interface{&first, &second}, nil).
				Once()
		},
		expected:      []string{"inter0", "inter1"},
		expectedError: nil,
	},
	{
		name: "empty",
		mockOnFunc: func(mockWifi *WiFiHandle) {
			mockWifi.On("Interfaces").
				Return(nil, nil).
				Once()
		},
		expected:      []string{},
		expectedError: nil,
	},
	{
		name: "error",
		mockOnFunc: func(mockWifi *WiFiHandle) {
			mockWifi.On("Interfaces").
				Return(nil, errExpected).
				Once()
		},
		expected:      nil,
		expectedError: errExpected,
	},
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetAddresses {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)

			testCase.mockOnFunc(mockWifi)

			service := myWifi.New(mockWifi)

			result, err := service.GetAddresses()

			if testCase.expectedError != nil {
				require.ErrorIs(t, err, testCase.expectedError)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.expected, result)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)

			testCase.mockOnFunc(mockWifi)

			service := myWifi.New(mockWifi)

			result, err := service.GetNames()

			if testCase.expectedError != nil {
				require.ErrorIs(t, err, testCase.expectedError)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.expected, result)
		})
	}
}
