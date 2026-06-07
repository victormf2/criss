package handlers_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victormf2/criss/di"
	"github.com/victormf2/criss/di/internal/examples/gin/handlers"
	"github.com/victormf2/criss/di/internal/examples/gin/mocks"
	"github.com/victormf2/criss/di/internal/examples/gin/repositories"
	"go.uber.org/mock/gomock"
)

func TestCreateUser(t *testing.T) {
	t.Parallel()

	root := di.NewContainer()
	mocks.RegisterTestServices(root)

	ctrl := gomock.NewController(t)

	t.Run("Test user creation", func(t *testing.T) {
		t.Parallel()

		c := di.CreateChildContainer(root)

		// See how you don't need to provide every dependency for CreateUserHandler
		// as they are already provided by the Container.
		//
		// You just have to override those you want to control in your test.
		mockUserRepository := mocks.NewMockIUserRepository(ctrl)
		di.RegisterValue[repositories.IUserRepository](c, mockUserRepository)
		mockUserRepository.EXPECT().Create(&repositories.User{
			Name:  "John Doe",
			Email: "john.doe@example.com",
		}).DoAndReturn(func(user *repositories.User) error {
			user.ID = 1
			return nil
		})

		ctx := di.WithContainer(t.Context(), c)
		handler, err := di.Resolve[*handlers.CreateUserHandler](ctx)
		require.NoError(t, err)

		input := &handlers.CreateUserInput{
			Name:  "John Doe",
			Email: "john.doe@example.com",
		}
		out, err := handler.Handle(input)
		require.NoError(t, err)

		require.Equal(t, &handlers.CreateUserOutput{ID: 1}, out)
	})
}
