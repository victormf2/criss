package expectations_test

import (
	"testing"

	"github.com/victormf2/criss/test/internal"
	"github.com/victormf2/criss/test/internal/expect/expectations"
	"github.com/victormf2/criss/test/internal/expect/matchers"
	"github.com/victormf2/criss/test/internal/mock"
)

func TestToHaveBeenCalled(t *testing.T) {

	t.Run("should pass when function is called", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := expectations.NewExpector(mockFunction)

		mockFunction.Call(1)

		mockT := &internal.MockT{}
		expector.ToHaveBeenCalled(mockT)

		if mockT.Failed {
			t.Fatalf("expected to pass, but failed")
		}
	})

	t.Run("should fail when function is not called", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := expectations.NewExpector(mockFunction)

		mockT := &internal.MockT{}
		expector.ToHaveBeenCalled(mockT)

		if !mockT.Failed {
			t.Fatalf("expected to fail, but passed")
		}
	})

	t.Run("should pass when call matches", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := expectations.NewExpector(mockFunction)

		mockFunction.Call(1)

		mockT := &internal.MockT{}
		expector.ToHaveBeenCalled(mockT, matchers.NewCallMatcher().WithArgs(1))

		if mockT.Failed {
			t.Fatalf("expected to pass, but failed")
		}
	})

	t.Run("should fail when call does not match", func(t *testing.T) {
		mockFunction := mock.NewMockFunction("mock", func(_ int) int {
			return 0
		})
		expector := expectations.NewExpector(mockFunction)

		mockFunction.Call(1)

		mockT := &internal.MockT{}
		expector.ToHaveBeenCalled(mockT, matchers.NewCallMatcher().WithArgs(2))

		if !mockT.Failed {
			t.Fatalf("expected to fail, but passed")
		}
	})

}
