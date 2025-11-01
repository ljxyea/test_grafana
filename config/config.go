package config

import (
    "fmt"
    "go.uber.org/zap"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

type Config struct {
    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    ServerPort string
}

func NewConfig() *Config {
    return &Config{
        DBHost:     "mysql",
        DBPort:     "3306",
        DBUser:     "root",
        DBPassword: "password",
        DBName:     "myapp",
        ServerPort: "1024",
    }
}

type User struct {
    ID    uint   `json:"id" gorm:"primaryKey"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

func InitDB(config *Config) (*gorm.DB, error) {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
    
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }
    
    // 自动迁移
    db.AutoMigrate(&User{})
    
    // 插入示例数据
    var count int64
    db.Model(&User{}).Count(&count)
    if count == 0 {
        users := []User{
            {Name: "张三", Email: "zhangsan@example.com"},
            {Name: "李四", Email: "lisi@example.com"},
            {Name: "王五", Email: "wangwu@example.com"},
        }
        db.Create(&users)
    }
    
    return db, nil
}

func InitLogger() (*zap.Logger, error) {
    config := zap.NewProductionConfig()
    config.OutputPaths = []string{"stdout"}
    return config.Build()
}
