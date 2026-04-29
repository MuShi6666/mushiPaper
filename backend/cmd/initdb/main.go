package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 先连接到MySQL服务器（不指定数据库）
	dsn := "root:1884715157@tcp(103.14.33.96:3306)/"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 创建数据库
	createDBSQL := "CREATE DATABASE IF NOT EXISTS mushipaper CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
	_, err = db.Exec(createDBSQL)
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}

	fmt.Println("Database 'mushipaper' created successfully!")

	// 验证数据库是否创建成功
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("MySQL connection verified!")
}
