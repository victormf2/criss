package mock_expect_test

import (
	"testing"

	"github.com/victormf2/criss/test/mock"
	"github.com/victormf2/criss/test/mock_expect"
	"github.com/victormf2/criss/test/runtime"
)

func TestToHaveBeenCalled(t *testing.T) {

	t.Run("should pass when function is called", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := mock_expect.It(mockFunction)

		mockFunction.Call(1)

		mockT := &runtime.MockT{}
		expector.ToHaveBeenCalled(mockT)

		if mockT.Failed {
			t.Fatalf("expected to pass, but failed")
		}
	})

	t.Run("should fail when function is not called", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := mock_expect.It(mockFunction)

		mockT := &runtime.MockT{}
		expector.ToHaveBeenCalled(mockT)

		if !mockT.Failed {
			t.Fatalf("expected to fail, but passed")
		}
	})

	t.Run("should pass when call matches", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := mock_expect.It(mockFunction)

		mockFunction.Call(1)

		mockT := &runtime.MockT{}
		expector.ToHaveBeenCalled(mockT, mock_expect.NewCallMatcher().WithArgs(1))

		if mockT.Failed {
			t.Fatalf("expected to pass, but failed")
		}
	})

	t.Run("should fail when call does not match", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := mock_expect.It(mockFunction)

		mockFunction.Call(1)

		mockT := &runtime.MockT{}
		expector.ToHaveBeenCalled(mockT, mock_expect.NewCallMatcher().WithArgs(2))

		if !mockT.Failed {
			t.Fatalf("expected to fail, but passed")
		}
	})

}
