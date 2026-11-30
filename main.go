package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type CheckResult struct {
	Url     string
	Status  string
	Elapsed time.Duration
	Err     error
}

func httpChecker(url string, client *http.Client) (CheckResult, error) {

	// Go automatically uses monotonic clock
	start := time.Now()
	resp, err := client.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		// log.Printf("Request failed %v", err)
		return CheckResult{
			Url:     url,
			Elapsed: elapsed,
		}, err
	}
	defer resp.Body.Close()

	result := CheckResult{
		Url:     url,
		Status:  resp.Status,
		Elapsed: elapsed,
	}

	return result, err
}

func worker(id int, jobs <-chan string, results chan<- CheckResult, client *http.Client) {
	for job := range jobs {
		result, err := httpChecker(job, client)

		if err != nil {
			result.Err = err
		}
		results <- result
	}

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

	const numWorkers = 2 // 1 worker works on one job
	const numJobs = 5    // number of jobs in queue can be larger

	jobs := make(chan string, numJobs)

	// http client with timeout
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	for i := 0; i < numWorkers; i++ {
		wg.Go(func() { // start go routine and register worker with wait group
			worker(i, jobs, results, client)
		})
	}

	// read file line by line (each line is site)
	scanner := bufio.NewScanner(file)

	// async submission of jobs
	go func() {
		for scanner.Scan() {
			jobs <- scanner.Text() // url
		}

		// after we process all jobs, then indicate the channel is closed otherwise the workers wait forever
		close(jobs)
	}()

	// prevents deadlock if worker waiting for main to recv, and main waiting for worker to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("URL: %s | Status: %s | Latency: %v", result.Url, result.Status, result.Elapsed)
		if result.Err != nil {
			fmt.Printf(" | ERROR: %v", result.Err)
		}
		fmt.Print("\n")
	}

	// check if scanner stopped becaue of error that's not eof
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

}
