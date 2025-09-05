package main

import (
	"github.com/TwiLightDM/tasks-service/internal/configs"
	"github.com/TwiLightDM/tasks-service/internal/database"
	"github.com/TwiLightDM/tasks-service/internal/task"
	"github.com/TwiLightDM/tasks-service/internal/transport/grpc"
	grpc2 "google.golang.org/grpc"
	"log"
)

func main() {
	cfg, err := configs.New()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.InitDB(cfg.HostDatabase, cfg.PortDatabase, cfg.User, cfg.Password, cfg.DbName)
	if err != nil {
		log.Fatal(err)
	}

	repo := task.NewTaskRepository(db)
	svc := task.NewTaskService(repo)

	userClient, conn, err := grpc.NewUserClient("localhost:50051")
	if err != nil {
		log.Fatal(err)
	}

	defer func(conn *grpc2.ClientConn) {
		err = conn.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(conn)

	if err = grpc.RunGRPC(svc, userClient); err != nil {
		log.Fatalf("gRPC сервер завершился с ошибкой: %v", err)
	}
}
