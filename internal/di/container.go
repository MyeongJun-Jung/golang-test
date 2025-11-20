package di

import (
	workapp "go-exam/internal/app/work"
	"go-exam/internal/domain/user"
	"go-exam/internal/domain/work"
	"go-exam/internal/infra/repo"
	"go-exam/internal/policy"
	workquery "go-exam/internal/query/work"
	userapi "go-exam/internal/web/api/v1/user"
	workapi "go-exam/internal/web/api/v1/work"
	"go-exam/internal/web/ws"
	"net/http"
)

type Container struct {
	UserController *userapi.Controller
	WorkController *workapi.Controller
	WsHandler      http.Handler
}

func NewContainer() *Container {
	userRepo := repo.NewUserRepo()
	workRepo := repo.NewWorkRepo()

	userService := user.NewService(userRepo)
	workService := work.NewService(workRepo)

	workPolicy := policy.NewWorkPolicy(userRepo)
	workUC := workapp.NewWorkUsecase(workService, workPolicy)

	workQuery := workquery.NewWorkWithUserQuery(workRepo, userRepo)

	userCtrl := userapi.NewController(userService)
	workCtrl := workapi.NewController(workUC, workQuery)

	hub := ws.NewHub()
	go hub.Run()
	wsHandler := ws.Routes(hub)

	return &Container{
		UserController: userCtrl,
		WorkController: workCtrl,
		WsHandler:      wsHandler,
	}
}
