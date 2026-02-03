package main

import (
	"bookitAuth/entities"
	"bookitAuth/handlers"
	"bookitAuth/repositories"
	"bookitAuth/services"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/streadway/amqp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"log"
	"net/http"
)

var gormDB *gorm.DB

func InitDB() {
	connection := "user=postgres password=Postgresql1995! dbname=bookitAuth host=db port=5432 sslmode=disable"
	var err error
	gormDB, err = gorm.Open(postgres.Open(connection), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	gormDB.Exec(`
        DO $$
        BEGIN
            IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'user_role') THEN
                CREATE TYPE user_role AS ENUM ('client', 'staff', 'owner', 'admin');
            END IF;
        END$$;
    `)

	errTwo := gormDB.AutoMigrate(&entities.UserAuth{})
	if errTwo != nil {
		log.Fatalf("Failed to auto-migrate: %v", errTwo)
	}
}

func CloseDB() {
	db, err := gormDB.DB()
	if err != nil {
		return
	}

	errTwo := db.Close()
	if errTwo != nil {
		return
	}
}

func main() {
	InitDB()
	defer CloseDB()

	rabbitURL := "amqp://guest:guest@rabbitmq:5672/"
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatal("RabbitMQ connection error", err)
	}
	defer conn.Close()

	ch, errTwo := conn.Channel()
	if errTwo != nil {
		log.Fatal("Channel error ", errTwo)
	}
	defer ch.Close()

	errThree := ch.ExchangeDeclare(
		"event_exchange",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if errThree != nil {
		log.Fatal("Exchange declare error ", errThree)
	}

	q, errFour := ch.QueueDeclare(
		"user_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if errFour != nil {
		log.Fatal("Queue declare error", errFour)
	}

	errFive := ch.QueueBind(
		q.Name,
		"user.create",
		"event_exchange",
		false,
		nil,
	)
	if errFive != nil {
		log.Fatal("Queue bind error", errFive)
	}

	var eventService services.EventService
	eventServ := services.NewEventService(ch, "event_exchange", "user.create")
	eventService = eventServ

	var authRepository repositories.AuthRepository
	authRepo := repositories.NewAuthRepository(gormDB)
	authRepository = authRepo

	var authService services.AuthService
	authServ := services.NewAuthService(authRepository, eventService)
	authService = authServ

	var authHandler handlers.AuthHandler
	authHand := handlers.NewAuthHandler(authService)
	authHandler = authHand

	router := mux.NewRouter()
	router.HandleFunc("/registrate", authHandler.RegisterUser).Methods("POST")
	router.HandleFunc("/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/get-users", authHandler.GetAllUsers).Methods("GET")

	server := http.Server{
		Addr:    ":5050",
		Handler: router,
	}
	errSix := server.ListenAndServe()
	if errSix != nil {
		log.Fatal("Server can not start : ", errSix)
	}
}
