// Package database 数据库操作
package database

import (
	"database/sql"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"time"
)

// PGDB 对象
var PGDB *gorm.DB
var PGSQLDB *sql.DB
var PGMOD string

// SetupPgsql 初始化 postgres
func SetupPgsql() {
	dbConfig := postgres.Config{
		DSN:                  PGDsn(),
		PreferSimpleProtocol: false,
	}
	// 连接数据库，并设置 GORM 的日志模式
	connectPgsql(dbConfig, logger.NewGormLogger())
	// 设置最大连接数
	PGSQLDB.SetMaxOpenConns(config.GetInt("database.pgsql.max_open_connections"))
	// 设置最大空闲连接数
	PGSQLDB.SetMaxIdleConns(config.GetInt("database.pgsql.max_idle_connections"))
	// 设置每个链接的过期时间
	PGSQLDB.SetConnMaxLifetime(time.Duration(config.GetInt("database.pgsql.max_life_seconds")) * time.Second)
	PGMOD = config.GetString("database.pgsql.mod")
}

func PGDsn() string {
	return "host=" + config.Get("database.pgsql.host") + " user=" + config.Get("database.pgsql.username") + " password=" + config.Get("database.pgsql.password") + " dbname=" + config.Get("database.pgsql.database") + " port=" + config.Get("database.pgsql.port") + " " + config.Get("database.pgsql.config")
}

// connectPgsql 连接数据库
func connectPgsql(dbConfig postgres.Config, _logger gormlogger.Interface) {
	// 使用 gorm.Open 连接数据库
	var err error
	PGDB, err = gorm.Open(postgres.New(dbConfig), &gorm.Config{
		Logger: _logger,
	})
	// 处理错误
	if err != nil {
		panic("failed to connectPgsql: " + err.Error())
	}

	// 获取底层的 sqlDB
	PGSQLDB, err = PGDB.DB()
	if err != nil {
		panic("failed to connectPgsql: " + err.Error())
	}
}
