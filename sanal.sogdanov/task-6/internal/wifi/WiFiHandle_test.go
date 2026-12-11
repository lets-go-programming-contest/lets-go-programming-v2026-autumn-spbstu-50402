package wifi

import (
	mdlayherwifi "github.com/mdlayher/wifi"
	mock "github.com/stretchr/testify/mock"
)

type MockWiFiHandle struct {
	mock.Mock
}

func (_m *MockWiFiHandle) Interfaces() ([]*mdlayherwifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	var r0 []*mdlayherwifi.Interface
	var r1 error
	if rf, ok := ret.Get(0).(func() ([]*mdlayherwifi.Interface, error)); ok {
		return rf()
	}
	if rf, ok := ret.Get(0).(func() []*mdlayherwifi.Interface); ok {
		r0 = rf()
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]*mdlayherwifi.Interface)
		}
	}

	if rf, ok := ret.Get(1).(func() error); ok {
		r1 = rf()
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func NewMockWiFiHandle(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockWiFiHandle {
	mock := &MockWiFiHandle{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
