package rest

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"todo-list-api/config"
	"todo-list-api/rest/handlers/todo"
	"todo-list-api/rest/handlers/user"
	middleware "todo-list-api/rest/middlewares"
)

type Server struct {
	cnf         *config.Config
	todoHandler *todo.Handler
	userHandler *user.Handler
	middlewares *middleware.Middlewares
}

func NewServer(
	cnf *config.Config,
	todoHandler *todo.Handler,
	userHandler *user.Handler,
	middlewares *middleware.Middlewares,
) *Server {
	return &Server{
		cnf:         cnf,
		todoHandler: todoHandler,
		userHandler: userHandler,
		middlewares: middlewares,
	}
}

func (server *Server) Start() {
	manager := middleware.NewManager(server.middlewares)
	manager.Use(
		middleware.Preflight,
		middleware.Cors,
		middleware.Logger,
		server.middlewares.RateLimit,
	)

	mux := http.NewServeMux()

	server.todoHandler.RegisterRoutes(mux, manager)
	server.userHandler.RegisterRoutes(mux, manager)

	wrappedMux := manager.WrapMux(mux)

	address := ":" + strconv.Itoa(server.cnf.HttpPort)

	fmt.Println("server running on", address)
	err := http.ListenAndServe(address, wrappedMux)
	if err != nil {
		fmt.Println("Error starting the server", err)
		os.Exit(1)
	}
}
