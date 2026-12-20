package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	graphql_handler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/devfullcycle/20-CleanArch/internal/infra/database"
	"github.com/devfullcycle/20-CleanArch/internal/infra/graph"
	"github.com/devfullcycle/20-CleanArch/internal/infra/grpc/pb"
	"github.com/devfullcycle/20-CleanArch/internal/infra/grpc/service"
	"github.com/devfullcycle/20-CleanArch/internal/infra/web"
	"github.com/devfullcycle/20-CleanArch/internal/infra/web/webserver"
	"github.com/devfullcycle/20-CleanArch/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func envOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	dbDriver := envOrDefault("DB_DRIVER", "mysql")
	dbHost := envOrDefault("DB_HOST", "localhost")
	dbPort := envOrDefault("DB_PORT", "3306")
	dbUser := envOrDefault("DB_USER", "root")
	dbPassword := envOrDefault("DB_PASSWORD", "root")
	dbName := envOrDefault("DB_NAME", "orders")

	webServerPort := envOrDefault("WEB_SERVER_PORT", "8000")
	grpcServerPort := envOrDefault("GRPC_SERVER_PORT", "50051")
	graphQLServerPort := envOrDefault("GRAPHQL_SERVER_PORT", "8080")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	var db *sql.DB
	var err error
	for i := 0; i < 30; i++ {
		db, err = sql.Open(dbDriver, dsn)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			break
		}
		log.Printf("Aguardando o banco de dados... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Houve um erro ao conectar com o banco de dados: %v", err)
	}
	defer db.Close()

	m, err := migrate.New(
		"file://migrations",
		fmt.Sprintf("%s://%s", dbDriver, dsn),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}

	repo := database.NewOrderRepository(db)
	createOrderUseCase := usecase.NewCreateOrderUseCase(repo)
	listOrdersUseCase := usecase.NewListOrdersUseCase(repo)

	handler := web.NewWebOrderHandler(*createOrderUseCase, *listOrdersUseCase)
	webServer := webserver.NewWebServer(":" + webServerPort)
	webServer.AddHandler("POST /order", handler.Create)
	webServer.AddHandler("GET /order", handler.List)
	fmt.Println("Iniciando o Web server na porta: ", ":"+webServerPort)
	go webServer.Start()

	grpcServer := grpc.NewServer()
	orderService := service.NewOrderService(*createOrderUseCase, *listOrdersUseCase)
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	grpcListener, err := net.Listen("tcp", ":"+grpcServerPort)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Iniciando o gRPC server na porta: ", ":"+grpcServerPort)
	go func() {
		log.Fatal(grpcServer.Serve(grpcListener))
	}()

	graphQLServer := graphql_handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			CreateOrderUseCase: *createOrderUseCase,
			ListOrdersUseCase:  *listOrdersUseCase,
		},
	}))
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", graphQLServer)

	fmt.Println("Iniciando o GraphQL server na porta: ", ":"+graphQLServerPort)
	go func() {
		log.Fatal(http.ListenAndServe(":"+graphQLServerPort, nil))
	}()

	select {}
}
