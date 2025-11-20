package main

import (
	"fmt"
	"net/http"

	"go-exam/internal/di"
	"go-exam/internal/web"
)

func main() {
	c := di.NewContainer()
	r := web.NewRouter(c.UserController, c.WorkController, c.WsHandler)

	fmt.Println("🚀 Server running on :8080")
	http.ListenAndServe(":8080", r)
}
