package main

import (
	"context"
	"log"
	"net/http"

	"notarisapp/connect/db/datastore"
	postgresql "notarisapp/connect/db/sql"
	"notarisapp/domain/entities"
	"notarisapp/http/controllers"
	ports "notarisapp/ports/repo"
	"notarisapp/services"
	"notarisapp/services/helper"
)

func main() {
	db := postgresql.ConnectDB()
	err := db.AutoMigrate(&entities.User{}, &entities.VerifyCode{})
	if err != nil {
		log.Fatal("failed to migrate database:", err)
	}
	redis := datastore.NewRedisClient()
	log.Println("ping redis", redis.Ping(context.Background()))
	userRepo := ports.NewUserPort(db)

	mailService, err := helper.NewMailService()
	if err != nil {
		log.Fatal("failed to initialize mail service:", err)
	}

	userService := services.NewUserService(userRepo, mailService, redis)

	userController := controllers.NewBassicController(userService)

	http.HandleFunc("/api/v1/signup", userController.Signup)
	http.HandleFunc("/api/v1/signin", userController.Signin)
	http.HandleFunc("/api/v1/verify/code", userController.ConfirmVerify)
	http.HandleFunc("/api/v1/resend/otp", userController.ResendOTP)
	http.HandleFunc("/api/v1/request/reset-password", userController.ToForgotPassword)
	http.HandleFunc("/api/v1/reset-password", userController.ResetPassword)
	log.Println("Server running on :9090")
	log.Fatal(http.ListenAndServe(":9090", nil))
}
