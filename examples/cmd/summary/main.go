package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/PaddyFrenchman/AI/examples/stage01"
	"net/http"
	"os"
	"time"
)

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: summary 'question' sources.json")
	}
	data, err := os.ReadFile(os.Args[2])
	if err != nil {
		return err
	}
	var sources []stage01.Source
	if err = json.Unmarshal(data, &sources); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	started := time.Now()
	answer, usage, err := stage01.Call(ctx, client, stage01.Endpoint, os.Getenv("OPENAI_API_KEY"), os.Getenv("OPENAI_MODEL"), os.Args[1], sources)
	metadata := map[string]any{"elapsed_ms": time.Since(started).Milliseconds(), "usage": usage}
	_ = json.NewEncoder(os.Stderr).Encode(metadata)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(answer)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
