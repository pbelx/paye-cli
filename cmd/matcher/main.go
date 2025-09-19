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
		log.Fatalf("Usage: %s <paye_file> <nssf_file> <output_file>", os.Args[0])
	}

	payeFile := os.Args[1]
	nssfFile := os.Args[2]
	outputFile := os.Args[3]

	if err := runCLIMatcher(payeFile, nssfFile, outputFile); err != nil {
		log.Fatalf("CLI matching failed: %v", err)
	}
}

func runCLIMatcher(payeFile, nssfFile, outputFile string) error {
	log.Printf("🚀 Starting CLI NSSF Matching v2.0.0-STEP2-NSSFIC-GENERATION")
	log.Printf("📁 PAYE File: %s", payeFile)
	log.Printf("📁 NSSF File: %s", nssfFile)
	log.Printf("📤 Output File: %s (with Possible Matches and Weak Matches sheets + NSSFIC columns)", outputFile)

	// Check if input files exist
	if _, err := os.Stat(payeFile); os.IsNotExist(err) {
		return fmt.Errorf("PAYE file does not exist: %s", payeFile)
	}
	if _, err := os.Stat(nssfFile); os.IsNotExist(err) {
		return fmt.Errorf("NSSF file does not exist: %s", nssfFile)
	}

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(outputFile)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	startTime := time.Now()

	// Run the matching process
	stats, _, err := processing.EnhancedProcessMatchingWithProgress(payeFile, nssfFile, outputFile)
	if err != nil {
		return fmt.Errorf("matching process failed: %v", err)
	}

	totalTime := time.Since(startTime)

	// Print results summary
	log.Printf("✅ Processing completed successfully in %v", totalTime)
	log.Printf("📊 Results Summary:")
	log.Printf("   📋 Total Records: %d", stats.TotalRecords)
	log.Printf("   ✅ Matched: %d", stats.MatchedCount)
	log.Printf("   ❌ No Matches: %d", stats.NoMatches)
	log.Printf("   🏆 Excellent Matches (≥90%%): %d", stats.ExcellentMatches)
	log.Printf("   👍 Good Matches (70-89%%): %d", stats.GoodMatches)
	log.Printf("   🤔 Fair Matches (50-69%%): %d", stats.FairMatches)
	log.Printf("   ⚠️  Poor Matches (<50%%): %d", stats.PoorMatches)

	if stats.TotalRecords > 0 {
		matchRate := float64(stats.MatchedCount) / float64(stats.TotalRecords) * 100
		log.Printf("   📈 Match Rate: %.1f%%", matchRate)
	}

	log.Printf("💾 Results saved to: %s (2 sheets: Possible Matches + Weak Matches)", outputFile)

	return nil
}
