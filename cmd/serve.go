package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"todo-list-api/config"
	"todo-list-api/infra/db"
	"todo-list-api/infra/redis"
	"todo-list-api/repo"
	"todo-list-api/rest"
	todoHandler "todo-list-api/rest/handlers/todo"
	usrHandler "todo-list-api/rest/handlers/user"
	middleware "todo-list-api/rest/middlewares"
	"todo-list-api/todo"
	"todo-list-api/user"
)

func Serve() {
	cnf := config.GetConfig()

	dbCon, err := db.NewConnection(cnf.DB)
	if err != nil {
		fmt.Println("Error connecting to database:", err)
		os.Exit(1)
	}

	err = db.MigrateDB(dbCon, "./migrations")
	if err != nil {
		fmt.Println("Error migrating database:", err)
		os.Exit(1)
	}

	// auto-start redis
	cmd := exec.Command("sh", "./redis_up.sh")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Println("Warning: Failed to auto-start Redis via script:", err)
	}

	// redis
	rdb, err := redis.NewRedisClient(cnf.Redis)
	if err != nil {
		fmt.Println("Error connecting to redis:", err)
		os.Exit(1)
	}

	// repos
	userRepo := repo.NewUserRepo(dbCon)
	todoRepo := repo.NewTodoRepo(dbCon)

	// domains
	usrSvc := user.NewService(userRepo, cnf)
	todoSvc := todo.NewService(todoRepo, rdb)

	// middlewares
	middlewares := middleware.NewMiddlewares(cnf, rdb)

	// handlers
	todoHandler := todoHandler.NewHandler(cnf, todoSvc)
	userHandler := usrHandler.NewHandler(cnf, usrSvc)

	server := rest.NewServer(
		cnf,
		todoHandler,
		userHandler,
		middlewares,
	)
	server.Start()
}
