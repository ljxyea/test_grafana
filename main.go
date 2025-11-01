package main

import (
	"log"
	"myapp/config"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/gorm"
)

type App struct {
	DB     *gorm.DB
	Logger *zap.Logger
	Router *gin.Engine
}

func NewApp(db *gorm.DB, logger *zap.Logger) *App {
	app := &App{
		DB:     db,
		Logger: logger,
		Router: gin.Default(),
	}
	app.setupRoutes()
	return app
}

var logger *zap.Logger

func initLogger() {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.OutputPaths = []string{"stdout"}

	var err error
	logger, err = config.Build()
	if err != nil {
		log.Fatalf("无法初始化日志: %v", err)
	}
}

func (app *App) setupRoutes() {
	app.Router.GET("/api/user/list", app.getUserList)
	app.Router.GET("/health", app.healthCheck)
}

func (app *App) getUserList(c *gin.Context) {
	app.Logger.Info("获取用户列表")

	var users []config.User
	result := app.DB.Find(&users)
	if result.Error != nil {
		app.Logger.Error("查询用户失败", zap.Error(result.Error))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "无法获取用户列表",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    users,
	})
}

func (app *App) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "user-api",
	})
}

func (app *App) Run(port string) error {
	return app.Router.Run(":" + port)
}

func main() {

	// 初始化配置
	cfg := config.NewConfig()

	// 初始化日志
	initLogger()
	defer logger.Sync()

	// 初始化日志
	// logger, err := config.InitLogger()
	// if err != nil {
	// 	panic("初始化日志失败: " + err.Error())
	// }
	// defer logger.Sync()

	// 初始化数据库
	db, err := config.InitDB(cfg)
	if err != nil {
		logger.Fatal("连接数据库失败", zap.Error(err))
	}

	logger.Info("数据库连接成功")

	// 创建应用
	app := NewApp(db, logger)

	// 启动服务
	logger.Info("启动服务", zap.String("port", cfg.ServerPort))
	if err := app.Run(cfg.ServerPort); err != nil {
		logger.Fatal("启动服务失败", zap.Error(err))
	}
}
