package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tigusigalpa/bcs-trade-go"
	"github.com/tigusigalpa/bcs-trade-go/models"
)

func main() {
	ctx := context.Background()

	// IMPORTANT: This example requires trade-api-write scope
	cfg := &bcstrade.Config{
		RefreshToken: "your-refresh-token-here",
		ClientID:     bcstrade.ClientIDWrite, // Required for trading
	}

	client, err := bcstrade.New(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Create a limit buy order for 10 shares of SBER at 250.50
	price := 250.50
	order := &models.CreateOrderRequest{
		Side:          models.OrderSideBuy,
		OrderType:     models.OrderTypeLimit,
		OrderQuantity: 10,
		Ticker:        "SBER",
		ClassCode:     "TQBR",
		Price:         &price,
	}

	resp, err := client.Orders.Create(ctx, order)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Order created successfully!\n")
	fmt.Printf("Client Order ID: %s\n", resp.ClientOrderID)
	fmt.Printf("Status: %s\n", resp.Status)

	// Check order status
	status, err := client.Orders.Status(ctx, resp.ClientOrderID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nOrder Status:\n")
	fmt.Printf("Status: %s\n", status.Status)
	fmt.Printf("Filled: %d / %d\n", status.FilledQuantity, status.OrderQuantity)
	fmt.Printf("Price: %.2f\n", status.Price)
	fmt.Printf("Average Price: %.2f\n", status.AveragePrice)

	// Cancel the order if not filled
	if status.FilledQuantity < status.OrderQuantity {
		cancelResp, err := client.Orders.Cancel(ctx, resp.ClientOrderID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("\nOrder cancelled: %s\n", cancelResp.Status)
	}
}
