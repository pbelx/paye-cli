package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"nssf-cli-tools/pkg/processing"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatalf("Usage: %s <match_results_file> <output_file>", os.Args[0])
	}

	matchFile := os.Args[1]
	outputFile := os.Args[2]

	if err := runCLIAggregator(matchFile, outputFile); err != nil {
		log.Fatalf("CLI aggregation failed: %v", err)
	}
}

func runCLIAggregator(matchFile, outputFile string) error {
	log.Printf("🚀 Starting CLI NSSF Aggregation v2.0.0-STEP2")
	log.Printf("📁 Match Results File: %s", matchFile)
	log.Printf("📤 Output File: %s", outputFile)

	// Check if input file exists
	if _, err := os.Stat(matchFile); os.IsNotExist(err) {
		return fmt.Errorf("match results file does not exist: %s", matchFile)
	}

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(outputFile)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	startTime := time.Now()

	// Run the aggregation process
	err := processing.AggregateMatchResults(matchFile, outputFile)
	if err != nil {
		return fmt.Errorf("aggregation process failed: %v", err)
	}

	totalTime := time.Since(startTime)
	log.Printf("✅ Aggregation completed successfully in %v", totalTime)
	log.Printf("💾 Results saved to: %s", outputFile)

	return nil
}
