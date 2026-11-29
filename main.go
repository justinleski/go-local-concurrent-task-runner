package main

import (
	"fmt"
	"log"
	"net/http"
	"bufio"
	"os"
	// "strings"
	// "erros"
)

func httpChecker(url string) {

	// if !(strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://")) {
	// 	return errors.New("")
	// }

	resp, err := http.Get(url)

	if err != nil {
		log.Printf("Request failed %w", err)
	}

	fmt.Printf("%+v\n", resp)


}

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter a url: ")
	if scanner.Scan(){
		input := scanner.Text()
		httpChecker(input)
	}

}