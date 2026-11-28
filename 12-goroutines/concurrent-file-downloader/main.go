package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func DownloadFile(url, destDir string) error {
	filename := filepath.Base(url)
	filePath := filepath.Join(destDir, filename)
	out, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer out.Close()

	fmt.Println("Downloading", url)
	start := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		_ = os.Remove(filePath)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_ = os.Remove(filePath)
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("Downloading %s took %s\n", filename, time.Since(start))
	return nil
}

func SequentialDownloader(urls []string, destDir string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	start := time.Now()
	for _, url := range urls {
		if err := DownloadFile(url, destDir); err != nil {
			fmt.Printf("Error downloading %s: %s\n", url, err)
			continue
		}
	}

	fmt.Printf("Downloading %s took %s\n", urls, time.Since(start))
	return nil
}

type Result struct {
	URL      string
	Filename string
	Error    error
}

func ConcurrentDownloader(urls []string, destDir string, maxConcurrent int) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}

	results := make(chan Result)                  // to download concurrently
	limiter := make(chan struct{}, maxConcurrent) // to limit the number of goroutines

	var wg sync.WaitGroup
	start := time.Now()

	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()

			limiter <- struct{}{}
			defer func() { <-limiter }()
			if err := DownloadFile(url, destDir); err != nil {
				results <- Result{URL: url, Error: err}
				return
			}
			results <- Result{URL: url, Filename: filepath.Base(url)}
		}(url)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var errs []error

	for result := range results {
		if result.Error != nil {
			fmt.Printf("Error downloading %s: %s\n", result.URL, result.Error)
			errs = append(errs, result.Error)
		} else {
			fmt.Printf("Downloaded %s.\n", result.Filename)
		}
	}
	fmt.Printf("All downloads completed in %s\n", time.Since(start))
	if len(errs) > 0 {
		return fmt.Errorf("%d errors occurred", len(errs))
	}
	return nil
}

func main() {
	urls := []string{"https://raw.githubusercontent.com/golang/go/master/CONTRIBUTING.md",
		"https://jsonplaceholder.typicode.com/posts/1"}

	err := ConcurrentDownloader(urls, "./", 3)
	if err != nil {
		fmt.Println(err)
		return
	}
	log.Println("Done")
}
