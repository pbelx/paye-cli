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
	if len(os.Args) != 4 {
		log.Fatalf("Usage: %s <aggregated_file> <nssf_file> <output_file>", os.Args[0])
	}

	aggregatedFile := os.Args[1]
	nssfFile := os.Args[2]
	outputFile := os.Args[3]

	if err := runCLIFixMatch(aggregatedFile, nssfFile, outputFile); err != nil {
		log.Fatalf("CLI fix match failed: %v", err)
	}
}

func runCLIFixMatch(aggregatedFile, nssfFile, outputFile string) error {
	log.Printf("🚀 Starting CLI NSSF Fix Match v2.0.0-STEP2")
	log.Printf("📁 Aggregated PAYE File: %s", aggregatedFile)
	log.Printf("📁 NSSF Adjustment File: %s", nssfFile)
	log.Printf("📤 Output File: %s", outputFile)

	// Check if input files exist
	if _, err := os.Stat(aggregatedFile); os.IsNotExist(err) {
		return fmt.Errorf("aggregated PAYE file does not exist: %s", aggregatedFile)
	}
	if _, err := os.Stat(nssfFile); os.IsNotExist(err) {
		return fmt.Errorf("NSSF adjustment file does not exist: %s", nssfFile)
	}

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(outputFile)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	startTime := time.Now()

	// Run the fix match process
	err := processing.PerformFixMatch(aggregatedFile, nssfFile, outputFile)
	if err != nil {
		return fmt.Errorf("fix match process failed: %v", err)
	}

	totalTime := time.Since(startTime)
	log.Printf("✅ Fix match completed successfully in %v", totalTime)
	log.Printf("💾 Results saved to: %s", outputFile)

	return nil
}
