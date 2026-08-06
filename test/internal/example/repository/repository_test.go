package repository

import (
	"testing"

	"github.com/victormf2/criss/test/mock_expect"
)

func TestTestinho(t *testing.T) {
	ctx := t.Context()

	mockRepo := NewMockRepository()
	mockRepo.GetUser(ctx, "userId")

	mockRepo.MockGetUser.On()

	mock_expect.It(mockRepo.MockGetUser).
		ToHaveBeenCalled(t, mock_expect.Call().WithArgs(ctx, "userId").Times(1))

	mockRepo.SomethingReturnsInt()
	mockRepo.SomethingReturnsInt()
	mockRepo.SomethingReturnsInt()

	mock_expect.It(mockRepo.MockSomethingReturnsInt).
		ToHaveBeenCalled(t)

	mock_expect.It(mockRepo.MockSomethingReturnsInt).
		ToHaveBeenCalled(t, mock_expect.Call().AtMost(4))

	mock_expect.It(mockRepo.MockSomethingReturnsInt).
		ToHaveBeenCalled(t, mock_expect.Call().AtLeast(1))

	mock_expect.It(mockRepo.MockSomethingReturnsInt).
		ToHaveBeenCalled(t, mock_expect.Call().Times(3))

	mockRepo.MockSomethingReturnsInt.ResetCalls()

	mock_expect.It(mockRepo.MockSomethingReturnsInt).
		ToHaveBeenCalled(t, mock_expect.Call().Never())
}
