package main

import (
	"fmt"
	"log"
	"net/http"
	"bufio"
	"os"
	"time"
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

	// read file line by line (each line is site)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result := httpChecker(scanner.Text())
		fmt.Printf("URL: %s | Status: %s | Latency: %v\n", result.Url, result.Status, result.Elapsed)
	}

	// check if scanner stopped becaue of error that's not eof
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}	

}