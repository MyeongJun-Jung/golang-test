package di

import (
	"net/http"
	"net/http/httptest"

	workapp "go-exam/internal/app/work"
	"go-exam/internal/domain/user"
	"go-exam/internal/domain/work"
	"go-exam/internal/infra/repo"
	"go-exam/internal/policy"
	workquery "go-exam/internal/query/work"
	"go-exam/internal/web"
	userapi "go-exam/internal/web/api/v1/user"
	workapi "go-exam/internal/web/api/v1/work"
	"go-exam/internal/web/ws"
)

// TestContainer는 테스트 전용 DI Container.
// repo/service/controller를 모두 조립하고,
// 테스트에서 repo에 seed할 수 있도록 repo를 필드로 보관한다.
type TestContainer struct {
	// controllers
	UserController *userapi.Controller
	WorkController *workapi.Controller
	WsHandler      http.Handler

	// repositories (테스트에서 seed 가능)
	UserRepo *repo.UserRepo
	WorkRepo *repo.WorkRepo
}

// NewTestContainer는 테스트용 DI 조립기.
// 테스트에서는 반환된 container에서 repo에 seed 넣고,
// controller/router를 그대로 사용하면 된다.
func NewTestContainer() *TestContainer {

	// 1) infra: memory repos
	userRepo := repo.NewUserRepo()
	workRepo := repo.NewWorkRepo()

	// 2) services
	userService := user.NewService(userRepo)
	workService := work.NewService(workRepo)

	// 3) policy
	workPolicy := policy.NewWorkPolicy(userRepo)

	// 4) usecases
	workUC := workapp.NewWorkUsecase(workService, workPolicy)

	// 5) queries
	workQuery := workquery.NewWorkWithUserQuery(workRepo, userRepo)

	// 6) controllers
	userCtrl := userapi.NewController(userService)
	workCtrl := workapi.NewController(workUC, workQuery)

	// 7) ws
	hub := ws.NewHub()
	go hub.Run()
	wsHandler := ws.Routes(hub)

	return &TestContainer{
		UserController: userCtrl,
		WorkController: workCtrl,
		WsHandler:      wsHandler,

		UserRepo: userRepo,
		WorkRepo: workRepo,
	}
}

// ⭐ NewTestServer(): router + httptest.NewServer 인스턴스를 반환
func (c *TestContainer) NewTestServer() *httptest.Server {
	r := web.NewRouter(c.UserController, c.WorkController, c.WsHandler)
	return httptest.NewServer(r)
}
