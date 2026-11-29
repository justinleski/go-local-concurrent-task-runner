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

	// var status string
	// var elapsed time.Duration
	// var input string

	file, err := os.Open("sites.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close() // file close when main exits

	// read file line by line (each line is site)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		status, elapsed := httpChecker(scanner.Text())
		fmt.Printf("URL: %s | Status: %s | Latency: %v\n", scanner.Text(), status, elapsed)
	}

	// check if scanner stopped becaue of error that's not eof
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}	

}