package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fmt.Println("Ledger service started")
	if err := demonstrateValidation(); err != nil {
		return err
	}
	if err := setInitialBudgets(); err != nil {
		return err
	}

	file, err := os.Open("budgets.json")
	if err != nil {
		return fmt.Errorf("open budgets.json: %w", err)
	}
	defer file.Close()
	if err := LoadBudgets(bufio.NewReader(file)); err != nil {
		return fmt.Errorf("load budgets.json: %w", err)
	}
	fmt.Printf("Budget: Food = %d kopecks\n", budgets["Food"].Limit)

	date := time.Now()
	for _, tx := range []Transaction{
		{Amount: 200000, Category: "Food", Description: "Покупки на неделю", Date: date},
		{Amount: 250000, Category: "Food", Description: "Покупки к празднику", Date: date},
		{Amount: 100000, Category: "Food", Description: "Дополнительные покупки", Date: date},
	} {
		if err := AddTransaction(tx); err != nil {
			fmt.Printf("Transaction: %d kopecks -> rejected: %v\n", tx.Amount, err)
			continue
		}
		fmt.Printf("Transaction: %d kopecks -> success\n", tx.Amount)
	}

	fmt.Printf("Saved transactions: %d\n", len(ListTransactions()))
	for _, tx := range ListTransactions() {
		fmt.Printf("ID: %d | Amount (kopecks): %d | Category: %s | Description: %s | Date: %s\n",
			tx.ID, tx.Amount, tx.Category, tx.Description, tx.Date.Format(time.DateOnly))
	}
	return nil
}

func setInitialBudgets() error {
	for _, b := range []Budget{
		{Category: "Food", Limit: 500000},
		{Category: "Transport", Limit: 300000},
	} {
		if err := SetBudget(b); err != nil {
			return fmt.Errorf("set initial budget: %w", err)
		}
	}
	return nil
}

func demonstrateValidation() error {
	values := []Validatable{
		Transaction{Amount: 100000, Category: "Food", Date: time.Now()},
		Budget{Category: "Food", Limit: 500000},
	}
	for _, v := range values {
		if err := CheckValid(v); err != nil {
			return fmt.Errorf("check %T: %w", v, err)
		}
		fmt.Printf("Validation: %T -> success\n", v)
	}
	return nil
}
