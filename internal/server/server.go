package server

import (
	"fmt"
	customLogger "go-user-manager/internal/pkg/logger"
	"go-user-manager/internal/pkg/settings"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// NewDB 创建数据库连接并配置连接池
func NewDB() (*gorm.DB, error) {
	conf := settings.Conf.Database.MySQL

	// 构建 DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=Local",
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.DbName,
		conf.Charset,
		conf.ParseTime,
	)

	// 配置 GORM
	gormConfig := &gorm.Config{
		Logger:                 gormLogger.Default.LogMode(gormLogger.Info),
		SkipDefaultTransaction: false,
	}

	// 创建 GORM 连接
	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 获取底层的 sql.DB 对象来配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 重要：配置连接池参数
	sqlDB.SetMaxIdleConns(conf.MaxIdleConns)                                    // 最大空闲连接数
	sqlDB.SetMaxOpenConns(conf.MaxOpenConns)                                    // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Duration(conf.ConnMaxLifetime) * time.Second) // 连接最大存活时间
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)                                  // 连接最大空闲时间

	// 测试连接是否有效
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	customLogger.ZapLogger.Info("Database connection pool initialized successfully",
		zap.Int("max_idle_conns", conf.MaxIdleConns),
		// ...
	)

	return db, nil
}

// CloseDB 优雅关闭数据库连接
func CloseDB(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}
