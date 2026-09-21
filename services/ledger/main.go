package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	fmt.Println("Ledger service started")

	date := time.Now()
	for _, tx := range []Transaction{
		{Amount: 125050, Category: "Продукты", Description: "Покупки на неделю", Date: date},
		{Amount: 6500, Category: "Транспорт", Description: "Поездка на автобусе", Date: date},
		{Amount: 45000, Category: "Развлечения", Description: "Билет в кино", Date: date},
	} {
		if err := AddTransaction(tx); err != nil {
			log.Fatal(err)
		}
	}

	for _, tx := range ListTransactions() {
		fmt.Printf("ID: %d | Amount (kopecks): %d | Category: %s | Description: %s | Date: %s\n",
			tx.ID, tx.Amount, tx.Category, tx.Description, tx.Date.Format(time.DateOnly))
	}
}
