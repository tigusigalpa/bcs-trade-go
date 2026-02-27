package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tigusigalpa/bcs-trade-go"
)

func main() {
	ctx := context.Background()

	// Create client from environment variables
	// Set BCS_TRADE_REFRESH_TOKEN and optionally BCS_TRADE_CLIENT_ID
	client, err := bcstrade.NewFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Get portfolio
	portfolio, err := client.Portfolio.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Portfolio Summary:\n")
	fmt.Printf("Total Value: %.2f %s\n", portfolio.Summary.TotalValue, portfolio.Summary.Currency)
	fmt.Printf("Cash: %.2f %s\n", portfolio.Summary.Cash, portfolio.Summary.Currency)
	fmt.Printf("P&L: %.2f (%.2f%%)\n", portfolio.Summary.ProfitLoss, portfolio.Summary.ProfitLossPct)
	fmt.Printf("\nPositions:\n")

	for _, pos := range portfolio.Positions {
		fmt.Printf("  %s (%s): %d @ %.2f = %.2f %s (P&L: %.2f / %.2f%%)\n",
			pos.Ticker,
			pos.ClassCode,
			pos.Quantity,
			pos.MarketPrice,
			pos.MarketValue,
			pos.Currency,
			pos.ProfitLoss,
			pos.ProfitLossPct,
		)
	}
}
