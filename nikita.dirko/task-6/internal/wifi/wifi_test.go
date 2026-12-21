package wifi_test

//go:generate mockery

import (
	"bytes"
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"

	wifisvc "github.com/Alastor20/task-6/internal/wifi"
)

var errInterfaces = errors.New("alas")

func TestGetAddresses_Success(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)

	interfaces := []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
		{Name: "wlan1", HardwareAddr: net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}},
	}

	handle.EXPECT().Interfaces().Return(interfaces, nil)

	svc := wifisvc.New(handle)

	got, err := svc.GetAddresses()
	if err != nil {
		t.Fatalf("GetAddresses returned unexpected error: %v", err)
	}

	want := []net.HardwareAddr{
		interfaces[0].HardwareAddr,
		interfaces[1].HardwareAddr,
	}
	if len(got) != len(want) {
		t.Fatalf("len(got)=%d, want=%d (got=%v)", len(got), len(want), got)
	}

	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Fatalf("index %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestGetAddresses_Empty(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)
	handle.EXPECT().Interfaces().Return([]*wifi.Interface{}, nil)

	svc := wifisvc.New(handle)

	got, err := svc.GetAddresses()
	if err != nil {
		t.Fatalf("GetAddresses returned unexpected error: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("expected empty result, got %v", got)
	}
}

func TestGetAddresses_Error(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)

	handle.EXPECT().Interfaces().Return(nil, errInterfaces)

	svc := wifisvc.New(handle)

	_, err := svc.GetAddresses()
	if err == nil {
		t.Fatal("expected error from GetAddresses, got nil")
	}

	if !errors.Is(err, errInterfaces) {
		t.Fatalf("expected wrapped error to be %v, got %v", errInterfaces, err)
	}

	if err.Error() != "getting interfaces: "+errInterfaces.Error() {
		t.Fatalf("unexpected wrapped error: %v", err)
	}
}

func TestGetNames_Success(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)

	interfaces := []*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}

	handle.EXPECT().Interfaces().Return(interfaces, nil)

	svc := wifisvc.New(handle)

	got, err := svc.GetNames()
	if err != nil {
		t.Fatalf("GetNames returned unexpected error: %v", err)
	}

	want := []string{"wlan0", "wlan1"}
	if len(got) != len(want) {
		t.Fatalf("len(got)=%d, want=%d (got=%v)", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestGetNames_Empty(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)
	handle.EXPECT().Interfaces().Return([]*wifi.Interface{}, nil)

	svc := wifisvc.New(handle)

	got, err := svc.GetNames()
	if err != nil {
		t.Fatalf("GetNames returned unexpected error: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("expected empty result, got %v", got)
	}
}

func TestGetNames_Error(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)

	handle.EXPECT().Interfaces().Return(nil, errInterfaces)

	svc := wifisvc.New(handle)

	_, err := svc.GetNames()
	if err == nil {
		t.Fatal("expected error from GetNames, got nil")
	}

	if !errors.Is(err, errInterfaces) {
		t.Fatalf("expected wrapped error to be %v, got %v", errInterfaces, err)
	}

	if err.Error() != "getting interfaces: "+errInterfaces.Error() {
		t.Fatalf("unexpected wrapped error: %v", err)
	}
}
