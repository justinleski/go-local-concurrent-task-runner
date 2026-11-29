package main

import (
	"fmt"
	"log"
	"net/http"
	"bufio"
	"os"
	"time"
	"sync"
)

type CheckResult struct {
	Url string
	Status string
	Elapsed time.Duration
}

func httpChecker(url string) (CheckResult) {

	// Go automatically uses monotonic clock
	start := time.Now()
	resp, err := http.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		log.Printf("Request failed %w", err)
	}

	result := CheckResult{
		Url: url,
		Status: resp.Status,
		Elapsed: elapsed,
	}

	return result
}

func main() {

	file, err := os.Open("sites.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close() // file close when main exits

	// wait group will coordinate all workers?
	var wg sync.WaitGroup
	results := make(chan CheckResult) // channel, unbuffered that accepts type CheckResult

	// read file line by line (each line is site)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		url := scanner.Text()

		wg.Go(func() {
			result := httpChecker(url)
			results <- result // send data to channel, ordered in FIFO
		})

		
	}

	// prevens deadlock if worker waiting for main to recv, and main waiting for worker to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// wait for all workers
	// wg.Wait()
	for result := range results {
		fmt.Printf("URL: %s | Status: %s | Latency: %v\n", result.Url, result.Status, result.Elapsed)
	}

	// check if scanner stopped becaue of error that's not eof
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}	


	fmt.Println("All workers done")

}