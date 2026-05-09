package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func miner(ctx context.Context, wg *sync.WaitGroup, ch chan<- int, coal int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("END Miner")
			return
		default:
			ch <- coal
			time.Sleep(1 * time.Second)
		}

	}

}
func totcoal(wg *sync.WaitGroup, totalcoal *int, ch <-chan int) {
	defer wg.Done()
	for v := range ch {
		*totalcoal += v
	}

}
