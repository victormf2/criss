package setup

import (
	"database/sql"

	"github.com/victormf2/criss/di"
	"github.com/victormf2/criss/di/internal/examples/gin/handlers"
	"github.com/victormf2/criss/di/internal/examples/gin/infra"
	"github.com/victormf2/criss/di/internal/examples/gin/repositories"
)

func RegisterServices(c *di.Container) {

	di.RegisterValue(c, infra.DBConfig{
		Path: "./database.db",
	})
	di.RegisterSingleton[*sql.DB](c, infra.NewDB)
	di.RegisterScoped[repositories.IUserRepository](c, repositories.NewUserRepository)
	di.RegisterScoped[*handlers.GetUserByIDHandler](c, handlers.NewGetUserByIDHandler)
	di.RegisterScoped[*handlers.CreateUserHandler](c, handlers.NewCreateUserHandler)
	di.RegisterScoped[*handlers.UpdateUserHandler](c, handlers.NewUpdateUserHandler)
	di.RegisterScoped[*handlers.DeleteUserHandler](c, handlers.NewDeleteUserHandler)
}
