package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Trade struct {
	ID        uint
	Symbol    string
	TransType string
	Qty       int
	Price     float64
	Time      time.Time
}

var database *gorm.DB

func main() {
	dsn := "host=localhost user=app password=app123 dbname=usersdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	database = db
	database.AutoMigrate(&Trade{})

	var s string
	var t string
	var q int
	var p float64

	fmt.Println("Enter Symbol:")
	fmt.Scanln(&s)
	fmt.Println("Enter Type (BUY/SELL):")
	fmt.Scanln(&t)
	fmt.Println("Enter Qty:")
	fmt.Scanln(&q)
	fmt.Println("Enter Price:")
	fmt.Scanln(&p)

	trade := Trade{}
	trade.Symbol = s
	trade.TransType = t
	trade.Qty = q
	trade.Price = p
	trade.Time = time.Now()

	result := database.Create(&trade)
	if result.Error != nil {
		log.Println("error inserting:", result.Error)
	}

	var all []Trade
	database.Find(&all)
	m := make(map[string]int)
	for i := 0; i < len(all); i++ {
		if all[i].TransType == "BUY" {
			m[all[i].Symbol] += all[i].Qty
		} else if all[i].TransType == "SELL" {
			m[all[i].Symbol] -= all[i].Qty
		}
	}

	fmt.Println("Net Positions:")
	for k, v := range m {
		fmt.Println(k, v)
	}
}
