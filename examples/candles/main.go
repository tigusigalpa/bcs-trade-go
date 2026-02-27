package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tigusigalpa/bcs-trade-go"
	"github.com/tigusigalpa/bcs-trade-go/models"
)

func main() {
	ctx := context.Background()

	client, err := bcstrade.NewFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Get 7 days of hourly candles for SBER
	params := models.GetCandlesParams{
		ClassCode: "TQBR",
		Ticker:    "SBER",
		StartDate: time.Now().AddDate(0, 0, -7),
		EndDate:   time.Now(),
		TimeFrame: models.TimeFrameH1,
	}

	candles, err := client.MarketData.GetCandles(ctx, params)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Candles for %s:%s (%s)\n", candles.ClassCode, candles.Ticker, candles.TimeFrame)
	fmt.Printf("Period: %s to %s\n", candles.StartDate.Format("2006-01-02"), candles.EndDate.Format("2006-01-02"))
	fmt.Printf("Total bars: %d\n\n", len(candles.Bars))

	// Print last 10 bars
	start := len(candles.Bars) - 10
	if start < 0 {
		start = 0
	}

	for _, bar := range candles.Bars[start:] {
		fmt.Printf("%s: O=%.2f H=%.2f L=%.2f C=%.2f V=%.0f\n",
			bar.Time.Format("2006-01-02 15:04"),
			bar.Open,
			bar.High,
			bar.Low,
			bar.Close,
			bar.Volume,
		)
	}
}
