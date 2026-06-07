package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Code int
	URL  string
}

func NewResult(c int, u string) *Result {
	return &Result{
		Code: c,
		URL:  u,
	}
}

func worker(u string, c *http.Client, jobs <-chan string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for word := range jobs {
		fuzz := strings.ReplaceAll(u, "FUZZ", word)

		resp, err := c.Get(fuzz)
		if err != nil {
			continue
		}
		resp.Body.Close()

		results <- *NewResult(resp.StatusCode, fuzz)
	}
}

func main() {
	u := "http://localhost:7878/FUZZ"
	w := "wordlist.txt"
	workers := 10

	f, err := os.Open(w)
	if err != nil {
		fmt.Printf("[-] Error: %v\n", err)
		return
	}
	defer f.Close()

	var wg sync.WaitGroup
	jobs := make(chan string, 100)
	results := make(chan Result, 100)
	c := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: workers,
		},
	}

	for range workers {
		wg.Add(1)
		go worker(u, c, jobs, results, &wg)
	}

	go func() {
		for result := range results {
			if result.Code != http.StatusNotFound {
				fmt.Printf("[+] %d - %s\n", result.Code, result.URL)
			}
		}
	}()

	fmt.Printf("[+] Starting fuzzing on %s\n", u)
	fmt.Println("----------------------------------------")

	s := bufio.NewScanner(f)
	for s.Scan() {
		word := s.Text()

		if len(word) == 0 || strings.HasPrefix(word, "#") {
			continue
		}

		jobs <- word
	}
	close(jobs)
	wg.Wait()
	close(results)

	time.Sleep(1 * time.Second)
	if err := s.Err(); err != nil {
		fmt.Printf("[-] Error: %v\n", err)
	}

	fmt.Println("----------------------------------------")
	fmt.Println("[+] Fuzzing complete")
}
