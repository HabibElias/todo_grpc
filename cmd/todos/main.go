package main

import (
	"log"

	"github.com/HabibElias/todo_grpc/internal/config"
	router "github.com/HabibElias/todo_grpc/internal/presentation/http/routes"
	pb "github.com/HabibElias/todo_grpc/proto/pb/proto"
	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// config the service
	cfg := config.LoadConfig()

	// setup database
	config.SetupDatabase(*cfg)

	// setup grpc server
	go config.SetupTodosService(*cfg)

	// setup grpc client for http server
	conn, err := grpc.Dial("localhost:"+cfg.GRPCPort, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	grpcClient := pb.NewTodoServiceClient(conn)

	// setup http server
	app := fiber.New()
	router.SetupTodoRoutes(app, grpcClient)

	log.Print("The server is going to start on ", cfg.HTTPPort)
	log.Fatal(app.Listen(":" + cfg.HTTPPort))
}
