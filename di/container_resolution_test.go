package di

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContainerResolution(t *testing.T) {
	t.Parallel()

		t.Run("should resolve root container", func(t *testing.T) {
			t.Parallel()

			c := NewContainer()
			RegisterSingleton[ServiceWithContainer](c, NewServiceWithContainer)

			ctx := WithContainer(t.Context(), c)
			service, err := Resolve[ServiceWithContainer](ctx)
			require.NoError(t, err)

			container, err := Resolve[*Container](ctx)
			require.NoError(t, err)

		require.Same(t, c, service.container)
		require.Same(t, c, container)
	})

		t.Run("should resolve child container", func(t *testing.T) {
			t.Parallel()

			c := NewContainer()
			RegisterScoped[ServiceWithContainer](c, NewServiceWithContainer)

			childContainer := CreateChildContainer(c)

			ctx := WithContainer(t.Context(), childContainer)
			service, err := Resolve[ServiceWithContainer](ctx)
			require.NoError(t, err)

			container, err := Resolve[*Container](ctx)
			require.NoError(t, err)

		require.Same(t, childContainer, service.container)
		require.Same(t, childContainer, container)
		require.NotSame(t, childContainer, c)
	})
}

type ServiceWithContainer struct {
	container *Container
}

func NewServiceWithContainer(c *Container) ServiceWithContainer {
	return ServiceWithContainer{
		container: c,
	}
}
