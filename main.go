package main

import (
	"fmt"
	"log"
	"net/http"
	"bufio"
	"os"
	"time"
)

func httpChecker(url string) (string, time.Duration) {

	// Go automatically uses monotonic clock
	start := time.Now()
	resp, err := http.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		log.Printf("Request failed %w", err)
	}

	return resp.Status, elapsed
}

func main() {

	var status string
	var elapsed time.Duration
	var input string

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter a url: ")
	if scanner.Scan(){
		input = scanner.Text()
		status, elapsed = httpChecker(input)
	}

	fmt.Printf("URL: %s | Status: %s | Latency: %v\n", input, status, elapsed)

}