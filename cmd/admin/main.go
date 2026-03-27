package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	var (
		baseURL string
		path    string
	)
	flag.StringVar(&baseURL, "base-url", "http://127.0.0.1:8080", "Admin API base URL")
	flag.StringVar(&path, "path", "/debug/peers", "Admin API path")
	flag.Parse()

	resp, err := http.Get(baseURL + path)
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("read body: %v", err)
	}
	fmt.Printf("status=%d\n%s\n", resp.StatusCode, string(body))
}
