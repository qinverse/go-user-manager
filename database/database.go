package database

import (
	"fmt"
	"go-user-manager/internal/model"
	"go-user-manager/internal/pkg/settings"
	"go.uber.org/zap"
	"log"
	"time"

	customLogger "go-user-manager/internal/pkg/logger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var MDB *gorm.DB

func InitDatabase() {

	conf := settings.Conf.Database.MySQL

	// 使用配置文件中的参数构建 DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=Local",
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.DbName,
		conf.Charset,
		conf.ParseTime,
	)

	// 使用 zap 日志记录连接信息（可选，用于调试）
	customLogger.ZapLogger.Info("Connecting to database",
		zap.String("host", conf.Host),
		zap.Int("port", conf.Port),
		zap.String("database", conf.DbName),
	)

	var err error
	MDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 获取底层的 sql.DB 对象并设置连接池
	sqlDB, err := MDB.DB()
	if err != nil {
		log.Fatal("Failed to get database instance:", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大存活时间

	// 自动迁移（创建表）
	err = MDB.AutoMigrate(&model.User{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("MySQL database connected successfully")
}
