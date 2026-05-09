package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func postman(ctx context.Context, wg *sync.WaitGroup, ch chan<- string, text string) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("END postman")
			return
		default:
			ch <- text
			time.Sleep(1 * time.Second)
		}

	}

}
func totalpost(wg *sync.WaitGroup, slicetotalpost *[]string, ch <-chan string) {
	defer wg.Done()
	for v := range ch {
		*slicetotalpost = append(*slicetotalpost, v)
	}

}
