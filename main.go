package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

const defaultBaseURL = "https://api.github.com"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)

	}
}
func run() error {
	repo := flag.String("repo", "meshery/meshery", "Github Repository in owner/name format")
	timeout := flag.Duration("timeout", 5*time.Second, "HTTP request timeout")
	jsonOut := flag.Bool("json", false, "output stats as indented JSON")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	client := &http.Client{Timeout: *timeout}
	stats, err := fetchRepoStats(ctx, client, defaultBaseURL, *repo)
	if err != nil {
		return err
	}
	if *jsonOut {
		data, err := json.MarshalIndent(stats, "", " ")
		if err != nil {
			return fmt.Errorf("encode json: %w", err)
		}
		fmt.Println(string(data))
		return nil
	}
	fmt.Print(formatRepoStats(stats))
	return nil

}
