package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	employeeHandler "github.com/brajes/hsi-snbox-rest-api/handler/employee"
	healthHandler "github.com/brajes/hsi-snbox-rest-api/handler/health_check"
	userHandler "github.com/brajes/hsi-snbox-rest-api/handler/user"
	employeeRepo "github.com/brajes/hsi-snbox-rest-api/repository/employee"
	userRepo "github.com/brajes/hsi-snbox-rest-api/repository/user"
	employeeService "github.com/brajes/hsi-snbox-rest-api/service/employee"
	employeeModel "github.com/brajes/hsi-snbox-rest-api/service/employee/model"
	userService "github.com/brajes/hsi-snbox-rest-api/service/user"
	userModel "github.com/brajes/hsi-snbox-rest-api/service/user/model"
)

func main() {
	modelUserList := make([]userModel.User, 0)
	modelEmpList := make([]employeeModel.Employee, 0)

	usrRepository := userRepo.NewRepository(&modelUserList)
	usrService := userService.NewService(usrRepository)
	usrHandler := userHandler.NewHandler(usrService)

	empRepo := employeeRepo.NewRepository(&modelEmpList)
	empService := employeeService.NewService(empRepo)
	empHandler := employeeHandler.NewHandler(empService)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())
	e.Use(middleware.BodyLimit("50M"))
	e.Use(middleware.Recover())

	eg := e.Group("/api/v1")
	healthHandler.RegisterPath(eg)
	usrHandler.RegisterPath(eg)
	empHandler.RegisterPath(eg)

	go func() {
		if err := e.Start(":55667"); err != nil {
			e.Logger.Fatal("Shutting down server")
		}
	}()

	fmt.Println("Server started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal("Error shutting down server")
	} else {
		fmt.Println("Server stopped")
	}
}
