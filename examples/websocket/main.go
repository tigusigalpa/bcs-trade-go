package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tigusigalpa/bcs-trade-go"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client, err := bcstrade.NewFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Subscribe to real-time quotes for SBER and GAZP
	instruments := []string{"TQBR:SBER", "TQBR:GAZP"}
	quoteCh, errCh, err := client.WebSocket.Quotes(ctx, instruments)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Subscribed to real-time quotes. Press Ctrl+C to exit.")

	// Handle graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	for {
		select {
		case quote := <-quoteCh:
			fmt.Printf("[%s] %s:%s - Bid: %.2f, Ask: %.2f, Last: %.2f, Volume: %.0f\n",
				quote.Time.Format("15:04:05"),
				quote.ClassCode,
				quote.Ticker,
				quote.Bid,
				quote.Ask,
				quote.Last,
				quote.Volume,
			)

		case err := <-errCh:
			log.Printf("WebSocket error: %v", err)

		case <-sigCh:
			fmt.Println("\nShutting down...")
			cancel()
			return

		case <-ctx.Done():
			return
		}
	}
}
