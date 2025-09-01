package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type pUpdate struct {
	Ticker string
	Price  float64
	Time   time.Time
}

func generatePrice(ctx context.Context, ticker string, ch chan pUpdate, wg *sync.WaitGroup) {
	defer wg.Done()

	price := 1000.0 + rand.Float64()*1000

	for {
		select {
		case <-ctx.Done():
		default:

			time.Sleep(1 * time.Second)

			price += (rand.Float64() - 0.5) * 2

			ch <- pUpdate{
				Ticker: ticker,
				Price:  price,
				Time:   time.Now(),
			}
		}
	}
}

func main() {
	var n int
	fmt.Print("Enter number of stocks: ")
	fmt.Scan(&n)
	//tickers := []string{'AAPL', 'GOOGL', 'AMZN', 'MSFT', 'TSLA'}
	tickers := make([]string, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter ticker %d: ", i+1)
		fmt.Scan(&tickers[i])
	}

	ch := make(chan pUpdate)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	for _, ticker := range tickers {
		wg.Add(1)
		go generatePrice(ctx, ticker, ch, &wg)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()
	for update := range ch {
		fmt.Printf("[%s] %s: %.2f\n",
			update.Time.Format("15:04:05"),
			update.Ticker,
			update.Price,
		)
	}
}