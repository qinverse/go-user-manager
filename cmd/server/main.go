package main

import (
	"fmt"
	"go-user-manager/database"
	"go-user-manager/internal/handler"
	"go-user-manager/internal/pkg/settings"
	"go-user-manager/internal/repository"
	"go-user-manager/internal/service"

	"github.com/gin-gonic/gin"
	customLogger "go-user-manager/internal/pkg/logger"
)

func main() {
	// 1. 初始化配置
	fmt.Println("Initializing settings...")
	if err := settings.Init(); err != nil {
		panic("Failed to load config: " + err.Error())
	}

	// 检查配置是否真的加载了
	fmt.Println("Checking configuration...")
	if settings.Conf == nil {
		panic("settings.Conf is nil - configuration not loaded")
	}
	if settings.Conf.Log == nil {
		panic("settings.Conf.Log is nil - log configuration missing")
	}

	fmt.Printf("Config loaded: %+v\n", settings.Conf.Log)

	customLogger.Init()
	// 初始化数据库
	database.InitDatabase()

	// 初始化依赖
	userRepo := repository.NewUserRepository()
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// 创建 Gin 路由
	router := gin.Default()

	// 定义路由
	api := router.Group("/api/v1")
	{
		api.GET("/users", userHandler.GetAllUsers)
		api.GET("/users/:id", userHandler.GetUserByID)
		api.POST("/users", userHandler.CreateUser)
		api.PUT("/users/:id", userHandler.UpdateUser)
		api.DELETE("/users/:id", userHandler.DeleteUser)
	}

	// 启动服务器
	router.Run(":8080")
}
