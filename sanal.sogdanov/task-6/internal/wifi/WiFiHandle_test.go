package wifi_test

import (
	"fmt"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type MockWiFiHandle struct {
	mock.Mock
}

func (handle *MockWiFiHandle) Interfaces() ([]*mdwifi.Interface, error) {
	arguments := handle.Called()

	var interfaces []*mdwifi.Interface

	if value := arguments.Get(0); value != nil {
		result, ok := value.([]*mdwifi.Interface)
		if !ok {
			panic("Interfaces mock: first result must be a slice of Wi-Fi interfaces")
		}

		interfaces = result
	}

	if err := arguments.Error(1); err != nil {
		return interfaces, fmt.Errorf("mock Interfaces: %w", err)
	}

	return interfaces, nil
}

func NewMockWiFiHandle(t *testing.T) *MockWiFiHandle {
	t.Helper()

	handle := &MockWiFiHandle{}
	handle.Mock.Test(t)

	t.Cleanup(func() {
		handle.AssertExpectations(t)
	})

	return handle
}
