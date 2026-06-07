package setup

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"github.com/victormf2/criss/di"
	"github.com/victormf2/criss/di/internal/examples/gin/handlers"
)

func RegisterHttpServer(c *di.Container) {
	di.RegisterSingleton[*gin.Engine](c, func(c *di.Container) *gin.Engine {
		router := gin.Default()

	ctx := di.WithContainer(context.Background(), c)
	middlewares, err := di.ResolveAllWithKey[gin.HandlerFunc](ctx, "middleware")
	if err != nil {
		panic(fmt.Errorf("failed to resolve middlewares: %w", err))
	}
	router.Use(middlewares...)

		router.GET("/users/:id", func(gctx *gin.Context) {
			// You don't need to manually instantiate your handlers,
			// just leave it to di to do the work for you.
			ctx := di.WithContainer(context.Background(), c)
			handler, err := resolveHandler[*handlers.GetUserByIDHandler](gctx, ctx)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			input := &handlers.GetUserByIDInput{}
			err = gctx.ShouldBindUri(input)
			if err != nil {
				gctx.JSON(400, gin.H{"msg": err.Error()})
				return
			}

			output, err := handler.Handle(input)
			if err != nil {
				if errors.Is(err, handlers.ErrUserNotFound) {
					gctx.JSON(404, gin.H{"msg": err.Error()})
				} else {
					gctx.JSON(500, gin.H{"msg": err.Error()})
				}
				return
			}

			gctx.JSON(http.StatusOK, output)
		})

		router.POST("/users", func(gctx *gin.Context) {
			ctx := di.WithContainer(context.Background(), c)
			handler, err := resolveHandler[*handlers.CreateUserHandler](gctx, ctx)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			input := &handlers.CreateUserInput{}
			err = gctx.ShouldBindJSON(input)
			if err != nil {
				gctx.JSON(400, gin.H{"msg": err.Error()})
				return
			}

			output, err := handler.Handle(input)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			gctx.JSON(http.StatusOK, output)
		})

		router.PUT("/users", func(gctx *gin.Context) {
			ctx := di.WithContainer(context.Background(), c)
			handler, err := resolveHandler[*handlers.UpdateUserHandler](gctx, ctx)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			input := &handlers.UpdateUserInput{}
			err = gctx.ShouldBindJSON(input)
			if err != nil {
				gctx.JSON(400, gin.H{"msg": err.Error()})
				return
			}

			output, err := handler.Handle(input)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			gctx.JSON(http.StatusOK, output)
		})

		router.DELETE("/users/:id", func(gctx *gin.Context) {
			ctx := di.WithContainer(context.Background(), c)
			handler, err := resolveHandler[*handlers.DeleteUserHandler](gctx, ctx)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			input := &handlers.DeleteUserInput{}
			err = gctx.ShouldBindUri(input)
			if err != nil {
				gctx.JSON(400, gin.H{"msg": err.Error()})
				return
			}

			output, err := handler.Handle(input)
			if err != nil {
				gctx.JSON(500, gin.H{"msg": err.Error()})
				return
			}

			gctx.JSON(http.StatusOK, output)
		})

		return router
	})

	// Middlewares registration order matters, because they get resolved with ResolveAll
	di.RegisterSingletonWithKey[gin.HandlerFunc](c, "middleware", func() gin.HandlerFunc {
		return requestLogMiddleware
	})

	di.RegisterSingleton[*http.Server](c, func(router *gin.Engine) *http.Server {
		server := &http.Server{
			Addr:    ":8080",
			Handler: router,
		}
		return server
	})
	di.OnStart(c, func(server *http.Server) {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	})
	di.OnDispose(c, func(ctx context.Context, server *http.Server) {
		err := server.Shutdown(ctx)
		if err != nil {
			log.Fatal("Server forced to shutdown: ", err)
		}
	})
}

func requestLogMiddleware(c *gin.Context) {
	start := time.Now()

	// Process request
	c.Next()

	duration := time.Since(start)
	status := c.Writer.Status()
	method := c.Request.Method
	path := c.Request.URL.Path
	clientIP := c.ClientIP()

	log.Printf("[GIN] %v | %3d | %13v | %15s | %-7s %s\n",
		start.Format("2006/01/02 - 15:04:05"),
		status,
		duration,
		clientIP,
		method,
		path,
	)
}

// This hooks up gin handler functions with a child container.
// This way every request has a separate scope.
func containerMiddleware(rootContainer *di.Container) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// First create child container
		c := di.CreateChildContainer(rootContainer)

		// Then register specific context values to be used by Scoped services.
		di.RegisterValue(c, ctx)

		// Store the container in gin context to retrieve it in the handler functions.
		ctx.Set("container", c)

		ctx.Next()
	}
}

var ErrNoContainerInContext = errors.New("no container in context")

// This is a helper function to retrieve the required instance
// at a gin handler function.
func resolveHandler[T any](c *gin.Context, ctx context.Context) (T, error) {
	var zero T
	handler, err := di.Resolve[T](ctx)
	if err != nil {
		return zero, err
	}

	return handler, nil
}
