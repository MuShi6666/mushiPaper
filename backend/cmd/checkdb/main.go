package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:1884715157@tcp(103.14.33.96:3306)/mushipaper"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 检查users表
	fmt.Println("=== Users Table ===")
	var userCount int
	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	if err != nil {
		log.Printf("Error querying users: %v", err)
	} else {
		fmt.Printf("Total users: %d\n", userCount)
	}

	// 检查wallpapers表
	fmt.Println("\n=== Wallpapers Table ===")
	var wallpaperCount int
	err = db.QueryRow("SELECT COUNT(*) FROM wallpapers").Scan(&wallpaperCount)
	if err != nil {
		log.Printf("Error querying wallpapers: %v", err)
	} else {
		fmt.Printf("Total wallpapers: %d\n", wallpaperCount)
	}

	// 显示users表结构
	fmt.Println("\n=== Users Table Structure ===")
	rows, err := db.Query("DESCRIBE users")
	if err != nil {
		log.Printf("Error describing users table: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var field, fieldType, null, key, defaultVal, extra string
			rows.Scan(&field, &fieldType, &null, &key, &defaultVal, &extra)
			fmt.Printf("%s | %s | %s | %s | %s | %s\n", field, fieldType, null, key, defaultVal, extra)
		}
	}

	// 显示wallpapers表结构
	fmt.Println("\n=== Wallpapers Table Structure ===")
	rows2, err := db.Query("DESCRIBE wallpapers")
	if err != nil {
		log.Printf("Error describing wallpapers table: %v", err)
	} else {
		defer rows2.Close()
		for rows2.Next() {
			var field, fieldType, null, key, defaultVal, extra string
			rows2.Scan(&field, &fieldType, &null, &key, &defaultVal, &extra)
			fmt.Printf("%s | %s | %s | %s | %s | %s\n", field, fieldType, null, key, defaultVal, extra)
		}
	}
}
