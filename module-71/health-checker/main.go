package main

import (
	"fmt"
	"net/http"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Err        error
}

func main() {
	fmt.Println("--------- START ---------")
	start := time.Now()

	urls := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.twitter.com",
		"https://www.linkedin.com",
		"https://www.github.com",
		"https://www.youtube.com",
	}

	ch := make(chan Result)

	for _, url := range urls {
		// checkWebsite(url)
		go checkWebsite(ch, url)
	}

	for range urls {
		result := <-ch

		if result.Err != nil {
			fmt.Printf("Error checking %s: %v\n", result.URL, result.Err)
			continue
		}

		fmt.Printf("Status code for %s: %d\n", result.URL, result.StatusCode)
	}

	fmt.Printf("Time taken: %s\n", time.Since(start))
	fmt.Println("--------- END ---------")
}

func checkWebsite(ch chan Result, url string) {
	res, err := http.Get(url)

	if err != nil {
		ch <- Result{
			URL:        url,
			StatusCode: 0,
			Err:        err,
		}

		return
	}

	defer res.Body.Close()

	ch <- Result{
		URL:        url,
		StatusCode: res.StatusCode,
		Err:        nil,
	}
}
