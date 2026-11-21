package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/PaddyFrenchman/AI/examples/bankops"
	"github.com/PaddyFrenchman/AI/examples/stage01"
	"github.com/PaddyFrenchman/AI/examples/stage15"
)

func run() error {
	mode := flag.String("mode", "fixture", "fixture or openai; openai sends synthetic evidence and incurs API charges")
	budget := flag.Int64("token-budget", 100000, "total token reservations; unknown usage retains its hold")
	timeout := flag.Duration("timeout", 20*time.Second, "per analysis deadline")
	inputRate := flag.Int64("input-microusd-per-million", -1, "optional input price in micro-USD per million tokens")
	outputRate := flag.Int64("output-microusd-per-million", -1, "optional output price in micro-USD per million tokens")
	rateVersion := flag.String("rate-version", "", "required when rates supplied")
	flag.Parse()
	if *budget <= 0 {
		return fmt.Errorf("positive token budget required")
	}
	var a bankops.Analyst = bankops.FixtureAnalyst{}
	modelName := "fixture-script"
	if *mode == "openai" {
		key, model := os.Getenv("OPENAI_API_KEY"), os.Getenv("OPENAI_MODEL")
		if key == "" || model == "" {
			return fmt.Errorf("OPENAI_API_KEY and OPENAI_MODEL are required")
		}
		a = bankops.OpenAIAnalyst{Client: &http.Client{Timeout: *timeout}, Key: key, Model: model, Endpoint: stage01.Endpoint}
		modelName = model
	} else if *mode != "fixture" {
		return fmt.Errorf("unsupported mode")
	}
	var rate *bankops.RateCard
	if *inputRate >= 0 || *outputRate >= 0 {
		if *inputRate < 0 || *outputRate < 0 || *rateVersion == "" {
			return fmt.Errorf("both rates and rate-version are required")
		}
		rate = &bankops.RateCard{Version: *rateVersion, InputMicroUSDPerMillion: *inputRate, OutputMicroUSDPerMillion: *outputRate}
	}
	r := bankops.Runner{Analyst: a, Mode: *mode, Model: modelName, Budget: stage15.New(*budget), Rate: rate, Timeout: *timeout}
	ctx, cancel := context.WithTimeout(context.Background(), 3*(*timeout))
	defer cancel()
	observations, proof, err := bankops.CancellationScenario(ctx)
	if err != nil {
		return err
	}
	report, err := r.Replay(ctx, bankops.Principal{Actor: "alice"}, observations)
	if err != nil {
		return err
	}
	report.Cancellation = proof
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	return e.Encode(report)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
