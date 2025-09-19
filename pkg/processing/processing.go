package processing

import (
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"nssf-cli-tools/pkg/models"

	"github.com/xuri/excelize/v2"
)

// fastTokenMatch - Use pre-built index for faster matching (no NSSFIC generation)
func FastTokenMatch(targetName string, nssfData []models.NSSFRecord, tokenIndex map[string][]int, minSimilarity float64) *models.MatchResult {
	targetTokens := TokenizeAndNormalize(targetName)
	if len(targetTokens) == 0 {
		return nil
	}

	// Find candidate records that share at least one token
	candidateMap := make(map[int]int) // record index -> shared tokens count

	for _, token := range targetTokens {
		if indices, exists := tokenIndex[token]; exists {
			for _, idx := range indices {
				candidateMap[idx]++
			}
		}
	}

	// If no shared tokens, use traditional string matching on a subset
	if len(candidateMap) == 0 {
		return FindBestMatchTraditional(targetName, nssfData, minSimilarity)
	}

	// Score only the candidates
	var bestMatch *models.MatchResult
	bestScore := 0.0
	normalizedTarget := NormalizeName(targetName)

	for idx := range candidateMap {
		record := nssfData[idx]
		scheduleTokens := TokenizeAndNormalize(record.ScheduleName)

		// Calculate token similarity
		tokenSimilarity := CalculateTokenSimilarity(targetTokens, scheduleTokens)

		var finalScore float64
		if tokenSimilarity >= 0.7 {
			// High token similarity - use it directly
			finalScore = tokenSimilarity
		} else {
			// Lower token similarity - combine with string similarity
			normalizedSchedule := NormalizeName(record.ScheduleName)
			stringSimilarity := CalculateSimilarity(normalizedTarget, normalizedSchedule)
			combinedScore := (stringSimilarity * 0.6) + (tokenSimilarity * 0.4)
			finalScore = math.Max(stringSimilarity, combinedScore)
		}

		if finalScore > bestScore && finalScore >= minSimilarity {
			bestScore = finalScore
			nssfPtr := &record.NSSFNumber
			matchedPtr := &record.ScheduleName

			bestMatch = &models.MatchResult{
				NSSF:            nssfPtr,
				MatchedName:     matchedPtr,
				SimilarityScore: finalScore,
			}

			// Capture the NSSFIC from the NSSF record if it exists
			if record.NSSFIC != "" {
				bestMatch.MatchedNSSFIC = &record.NSSFIC
			}

			// Copy Serial and Period from NSSF record
			if record.Serial > 0 {
				bestMatch.NSSFSerial = &record.Serial
			}
			if record.Period != "" {
				bestMatch.NSSFPeriod = &record.Period
			}
		}
	}

	return bestMatch
}

// findBestMatchTraditional - Fallback to traditional string matching (no NSSFIC generation)
func FindBestMatchTraditional(targetName string, nssfData []models.NSSFRecord, minSimilarity float64) *models.MatchResult {
	var bestMatch *models.MatchResult
	bestScore := 0.0

	normalizedTarget := NormalizeName(targetName)

	// Only check first 1000 records to avoid performance issues
	maxCheck := len(nssfData)
	if maxCheck > 1000 {
		maxCheck = 1000
	}

	for i := 0; i < maxCheck; i++ {
		record := nssfData[i]
		if record.ScheduleName == "" {
			continue
		}

		normalizedSchedule := NormalizeName(record.ScheduleName)
		similarity := CalculateSimilarity(normalizedTarget, normalizedSchedule)

		if similarity > bestScore && similarity >= minSimilarity {
			bestScore = similarity
			nssfPtr := &record.NSSFNumber
			matchedPtr := &record.ScheduleName

			bestMatch = &models.MatchResult{
				NSSF:            nssfPtr,
				MatchedName:     matchedPtr,
				SimilarityScore: similarity,
			}

			// Capture the NSSFIC from the NSSF record if it exists
			if record.NSSFIC != "" {
				bestMatch.MatchedNSSFIC = &record.NSSFIC
			}

			// Copy Serial and Period from NSSF record
			if record.Serial > 0 {
				bestMatch.NSSFSerial = &record.Serial
			}
			if record.Period != "" {
				bestMatch.NSSFPeriod = &record.Period
			}
		}
	}

	return bestMatch
}

// parseNSSFData converts raw Excel data to NSSFRecord slice with flexible header detection and NSSFIC generation
func ParseNSSFData(rawData []map[string]interface{}) []models.NSSFRecord {
	var nssfData []models.NSSFRecord
	headerMappings := GetHeaderMappings()

	log.Printf("Parsing NSSF data from %d raw records", len(rawData))

	for _, record := range rawData {
		scheduleName := ""
		nssfNumber := ""
		var periodStartDate interface{}

		// Find schedule name using flexible header matching
		nameCol := FindColumnName(record, headerMappings.NameColumns)
		if nameCol != "" {
			if val, ok := record[nameCol]; ok && val != nil {
				scheduleName = fmt.Sprintf("%v", val)
			}
		}

		// Find NSSF number using flexible header matching
		nssfCol := FindColumnName(record, headerMappings.NSSFColumns)
		if nssfCol != "" {
			if val, ok := record[nssfCol]; ok && val != nil {
				// Use proper number formatting to avoid scientific notation
				nssfNumber = FormatNumber(val)
			}
		}

		// Find period start date for NSSFIC calculation
		periodCol := FindColumnName(record, headerMappings.PeriodColumns)
		if periodCol != "" {
			if val, ok := record[periodCol]; ok && val != nil {
				periodStartDate = val
			}
		}

		if scheduleName != "" && nssfNumber != "" {
			nssfRecord := models.NSSFRecord{
				ScheduleName: NormalizeName(scheduleName),
				NSSFNumber:   FormatNumber(nssfNumber),
			}

			// Generate NSSFIC if period start date is available
			if periodStartDate != nil {
				serial := DateToExcelSerial(periodStartDate)
				if serial > 0 {
					nssfRecord.Serial = serial
					nssfRecord.Period = ExcelSerialToYYYYMM(serial)
					nssfRecord.NSSFIC = GenerateNSSFIC(nssfNumber, serial)
				}
			}

			nssfData = append(nssfData, nssfRecord)
		}
	}

	log.Printf("Successfully parsed %d NSSF records", len(nssfData))
	return nssfData
}

// aggregatePayeRecords groups PAYE records by employee name and period, summing gross amounts
func AggregatePayeRecords(payeData []map[string]interface{}) []map[string]interface{} {
	headerMappings := GetHeaderMappings()
	groupedRecords := make(map[string]map[string]interface{})

	for _, record := range payeData {
		var name, gross, prd string

		// Extract name using flexible header matching
		nameCol := FindColumnName(record, headerMappings.NameColumns)
		if nameCol != "" {
			if val, ok := record[nameCol]; ok && val != nil {
				name = strings.TrimSpace(fmt.Sprintf("%v", val))
			}
		}

		// Extract gross using flexible header matching
		grossCol := FindColumnName(record, headerMappings.GrossColumns)
		if grossCol != "" {
			if val, ok := record[grossCol]; ok && val != nil {
				gross = FormatNumber(val)
			}
		}

		// Extract PRD using flexible header matching
		prdCol := FindColumnName(record, headerMappings.PeriodColumns)
		if prdCol != "" {
			if val, ok := record[prdCol]; ok && val != nil {
				periodStr := fmt.Sprintf("%v", val)
				if convertedPrd := ConvertDateToPeriod(periodStr); convertedPrd != "" {
					prd = convertedPrd
				} else {
					prd = periodStr
				}
			}
		}

		// Skip records without name or period
		if name == "" || prd == "" {
			continue
		}

		// Create a unique key for grouping
		key := name + "|" + prd

		if existingRecord, exists := groupedRecords[key]; exists {
			// Aggregate gross amounts
			if gross != "" {
				existingGross := ""
				if val, ok := existingRecord[grossCol]; ok && val != nil {
					existingGross = FormatNumber(val)
				}

				if existingGross != "" && gross != "" {
					existingGrossFloat, err1 := strconv.ParseFloat(existingGross, 64)
					grossFloat, err2 := strconv.ParseFloat(gross, 64)
					if err1 == nil && err2 == nil {
						totalGross := existingGrossFloat + grossFloat
						existingRecord[grossCol] = FormatNumber(totalGross)
					}
				} else if gross != "" {
					existingRecord[grossCol] = gross
				}
			}
		} else {
			// Create new grouped record
			groupedRecords[key] = make(map[string]interface{})
			for k, v := range record {
				groupedRecords[key][k] = v
			}
		}
	}

	// Convert map back to slice
	var aggregatedData []map[string]interface{}
	for _, record := range groupedRecords {
		aggregatedData = append(aggregatedData, record)
	}

	log.Printf("Aggregated PAYE records: %d original -> %d grouped", len(payeData), len(aggregatedData))
	return aggregatedData
}

// Enhanced processing function with progress tracking and NSSFIC generation
func EnhancedProcessMatchingWithProgress(payeFilePath, nssfFilePath, outputFilePath string) (*models.MatchStats, []models.MatchResult, error) {
	log.Printf("Reading input files...")

	// Read PAYE file
	payeData, err := ReadExcelFile(payeFilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("error reading PAYE file: %v", err)
	}
	log.Printf("Loaded %d records from PAYE file", len(payeData))

	// Read NSSF file
	nssfRawData, err := ReadExcelFile(nssfFilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("error reading NSSF file: %v", err)
	}
	nssfData := ParseNSSFData(nssfRawData)
	log.Printf("Loaded %d records from NSSF file", len(nssfData))

	// Pre-build token index for faster matching
	log.Printf("Building token index...")
	tokenIndex := BatchTokenizeNSSF(nssfData)
	log.Printf("Token index built with %d unique tokens", len(tokenIndex))

	var results []models.MatchResult
	stats := &models.MatchStats{TotalRecords: len(payeData)}
	startTime := time.Now()
	headerMappings := GetHeaderMappings()

	log.Printf("Processing %d PAYE records", len(payeData))

	for _, payeRecord := range payeData {
		var name, gross, prd string

		// Extract name using flexible header matching
		nameCol := FindColumnName(payeRecord, headerMappings.NameColumns)
		if nameCol != "" {
			if val, ok := payeRecord[nameCol]; ok && val != nil {
				name = fmt.Sprintf("%v", val)
			}
		}

		// Extract gross using flexible header matching
		grossCol := FindColumnName(payeRecord, headerMappings.GrossColumns)
		if grossCol != "" {
			if val, ok := payeRecord[grossCol]; ok && val != nil {
				gross = FormatNumber(val)
			}
		}

		// Extract PRD using flexible header matching
		prdCol := FindColumnName(payeRecord, headerMappings.PeriodColumns)
		if prdCol != "" {
			if val, ok := payeRecord[prdCol]; ok && val != nil {
				periodStr := fmt.Sprintf("%v", val)
				if convertedPrd := ConvertDateToPeriod(periodStr); convertedPrd != "" {
					prd = convertedPrd
				} else {
					prd = periodStr
				}
			}
		}

		result := models.MatchResult{
			Name:             name,
			Gross:            gross,
			PRD:              prd,
			AdditionalFields: make(map[string]interface{}),
		}

		// Copy additional fields from PAYE record
		for key, value := range payeRecord {
			result.AdditionalFields[key] = value
		}

		if name == "" {
			result.MatchQuality = "NO_MATCH"
			result.Priority = 6
			result.GuidanceComments = "NO NAME PROVIDED"
			stats.NoMatches++
		} else {
			// Use fast token matching with pre-built index
			bestMatch := FastTokenMatch(name, nssfData, tokenIndex, 0.05)

			if bestMatch != nil {
				matchQuality := GetMatchQuality(bestMatch.SimilarityScore)

				result.NSSF = bestMatch.NSSF
				result.MatchedName = bestMatch.MatchedName
				result.SimilarityScore = math.Round(bestMatch.SimilarityScore*10000) / 10000
				result.MatchQuality = matchQuality.Quality
				result.Priority = matchQuality.Priority
				result.GuidanceComments = matchQuality.Guidance
				result.MatchedNSSFIC = bestMatch.MatchedNSSFIC // Copy the NSSFIC from the NSSF file
				result.NSSFSerial = bestMatch.NSSFSerial       // Copy the Serial from the NSSF file
				result.NSSFPeriod = bestMatch.NSSFPeriod       // Copy the Period from the NSSF file

				// Generate NSSFIC for PAYE record using matched NSSF number and PRD
				if bestMatch.NSSF != nil && prd != "" {
					prdSerial := ConvertPRDToSerial(prd)
					if prdSerial > 0 {
						nssfic := GenerateNSSFIC(*bestMatch.NSSF, prdSerial)
						if nssfic != "" {
							result.NSSFIC = &nssfic
							result.PayeSerial = &prdSerial
						}
					}
				}

				stats.MatchedCount++

				// Count by quality
				switch {
				case bestMatch.SimilarityScore >= 0.9:
					stats.ExcellentMatches++
				case bestMatch.SimilarityScore >= 0.7:
					stats.GoodMatches++
				case bestMatch.SimilarityScore >= 0.5:
					stats.FairMatches++
				default:
					stats.PoorMatches++
				}
			} else {
				result.MatchQuality = "NO_MATCH"
				result.Priority = 6
				result.GuidanceComments = "NO MATCH FOUND - Requires manual search"
				stats.NoMatches++
			}
		}

		results = append(results, result)
	}

	// Sort results by priority (best matches first), then by similarity score
	sort.Slice(results, func(i, j int) bool {
		if results[i].Priority != results[j].Priority {
			return results[i].Priority < results[j].Priority
		}
		return results[i].SimilarityScore > results[j].SimilarityScore
	})

	// Write results to Excel file
	log.Printf("Writing results to Excel file...")
	if err := WriteResultsToExcel(results, outputFilePath); err != nil {
		return nil, nil, fmt.Errorf("error writing results: %v", err)
	}

	totalTime := time.Since(startTime)
	log.Printf("Processing completed in %v", totalTime)
	log.Printf("Results written to: %s", outputFilePath)

	return stats, results, nil
}

// batchTokenizeNSSF - Pre-process NSSF data for faster matching
func BatchTokenizeNSSF(nssfData []models.NSSFRecord) map[string][]int {
	tokenIndex := make(map[string][]int)

	for i, record := range nssfData {
		tokens := TokenizeAndNormalize(record.ScheduleName)
		for _, token := range tokens {
			tokenIndex[token] = append(tokenIndex[token], i)
		}
	}

	return tokenIndex
}

// readExcelFile reads an Excel file and returns the data as a slice of maps
func ReadExcelFile(filePath string) ([]map[string]interface{}, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %v", filePath, err)
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to get rows from sheet: %v", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("no data found in file")
	}

	// First row is headers
	headers := rows[0]
	var result []map[string]interface{}

	log.Printf("Excel headers found: %v", headers)

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		record := make(map[string]interface{})

		for j, header := range headers {
			if j < len(row) {
				cellValue := strings.TrimSpace(row[j])
				if cellValue != "" {
					// Try to convert to number if possible, but store as a formatted string
					if val, err := strconv.ParseFloat(cellValue, 64); err == nil {
						record[header] = FormatNumber(val)
					} else {
						record[header] = cellValue
					}
				}
			}
		}

		// Only add non-empty records
		if len(record) > 0 {
			result = append(result, record)
		}
	}

	return result, nil
}

// writeResultsToExcel writes the matching results to an Excel file with two sheets (with NSSFIC generation)
func WriteResultsToExcel(results []models.MatchResult, outputFilePath string) error {
	f := excelize.NewFile()
	defer f.Close()

	// Create two sheets
	goodMatchesSheet := "Possible Matches"
	weakMatchesSheet := "Weak Matches"
	f.NewSheet(goodMatchesSheet)
	f.NewSheet(weakMatchesSheet)
	f.DeleteSheet("Sheet1")

	// Create a style for text format to prevent scientific notation
	textStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 49, // Forces text format
	})
	if err != nil {
		log.Printf("Warning: Could not create text style for Excel: %v", err)
	}

	// Define headers
	headers := []string{
		"NAME", "GROSS", "PRD", "NSSF", "MATCHED_NAME",
		"SIMILARITY_SCORE", "MATCH_QUALITY", "PRIORITY", "GUIDANCE_COMMENTS",
		"PAYE_NSSFIC", "PAYE_SERIAL", "NSSF_FILE_NSSFIC", "NSSF_SERIAL", "NSSF_PERIOD",
	}

	// Separate results into good and weak matches
	var goodMatches []models.MatchResult
	var weakMatches []models.MatchResult

	for _, result := range results {
		// Consider matches with priority 1-3 as good/possible matches
		// Priority 4-5 are weak matches (POOR_MATCH, WEAK_MATCH, VERY_WEAK_MATCH, EXTREMELY_POOR_MATCH)
		if result.Priority <= 3 && result.MatchQuality != "NO_MATCH" {
			goodMatches = append(goodMatches, result)
		} else {
			weakMatches = append(weakMatches, result)
		}
	}

	// Function to write data to a sheet
	writeToSheet := func(sheetName string, data []models.MatchResult) {
		// Write headers
		for i, header := range headers {
			cell := fmt.Sprintf("%s1", string(rune('A'+i)))
			f.SetCellValue(sheetName, cell, header)
		}

		// Write data
		for i, result := range data {
			row := i + 2

			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), result.Name)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), result.Gross)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), result.PRD)

			if result.NSSF != nil {
				cell := fmt.Sprintf("D%d", row)
				f.SetCellValue(sheetName, cell, *result.NSSF)
				if textStyle != 0 {
					f.SetCellStyle(sheetName, cell, cell, textStyle)
				}
			}
			if result.MatchedName != nil {
				f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), *result.MatchedName)
			}

			f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), result.SimilarityScore)
			f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), result.MatchQuality)
			f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), result.Priority)
			f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), result.GuidanceComments)

			// Write NSSFIC data
			if result.NSSFIC != nil {
				cell := fmt.Sprintf("J%d", row)
				f.SetCellValue(sheetName, cell, *result.NSSFIC)
				if textStyle != 0 {
					f.SetCellStyle(sheetName, cell, cell, textStyle)
				}
			}
			if result.PayeSerial != nil {
				f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), *result.PayeSerial)
			}
			if result.MatchedNSSFIC != nil {
				cell := fmt.Sprintf("L%d", row)
				f.SetCellValue(sheetName, cell, *result.MatchedNSSFIC)
				if textStyle != 0 {
					f.SetCellStyle(sheetName, cell, cell, textStyle)
				}
			}
			if result.NSSFSerial != nil {
				f.SetCellValue(sheetName, fmt.Sprintf("M%d", row), *result.NSSFSerial)
			}
			if result.NSSFPeriod != nil {
				f.SetCellValue(sheetName, fmt.Sprintf("N%d", row), *result.NSSFPeriod)
			}

			// Apply text style to number columns to prevent scientific notation
			if textStyle != 0 {
				f.SetCellStyle(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), textStyle)
			}
		}

		// Set column widths for better readability
		columnWidths := map[string]float64{
			"A": 25, "B": 15, "C": 10, "D": 15, "E": 25,
			"F": 15, "G": 20, "H": 8, "I": 50,
			"J": 20, "K": 12, "L": 20, "M": 12, "N": 12,
		}

		for col, width := range columnWidths {
			f.SetColWidth(sheetName, col, col, width)
		}
	}

	// Write good matches to first sheet
	writeToSheet(goodMatchesSheet, goodMatches)

	// Write weak matches to second sheet
	writeToSheet(weakMatchesSheet, weakMatches)

	log.Printf("\U0001f4ca Sheet Summary:")
	log.Printf("   \u2705 Possible Matches: %d records", len(goodMatches))
	log.Printf("   \u26a0\ufe0f  Weak Matches: %d records", len(weakMatches))

	return f.SaveAs(outputFilePath)
}

// readMatchResultsFromExcel - Read match results from Excel file
func ReadMatchResultsFromExcel(filePath string) ([]models.MatchResult, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening Excel file: %v", err)
	}
	defer f.Close()

	var allResults []models.MatchResult

	// Read from "Possible Matches" sheet (sheet1) for aggregation
	sheetNames := []string{"Possible Matches"}

	for _, sheetName := range sheetNames {
		rows, err := f.GetRows(sheetName)
		if err != nil {
			log.Printf("Warning: Could not read sheet %s: %v", sheetName, err)
			continue
		}

		if len(rows) < 2 { // Need at least header + 1 data row
			continue
		}

		// Parse header row to find column indices
		headerRow := rows[0]
		colIndices := make(map[string]int)

		for i, header := range headerRow {
			colIndices[strings.ToLower(strings.TrimSpace(header))] = i
		}

		// Parse data rows
		for i := 1; i < len(rows); i++ {
			row := rows[i]
			if len(row) == 0 {
				continue
			}

			result := models.MatchResult{
				AdditionalFields: make(map[string]interface{}),
			}

			// Extract standard fields
			if idx, ok := colIndices["name"]; ok && idx < len(row) {
				result.Name = strings.TrimSpace(row[idx])
			}
			if idx, ok := colIndices["gross"]; ok && idx < len(row) {
				result.Gross = strings.TrimSpace(row[idx])
			}
			if idx, ok := colIndices["prd"]; ok && idx < len(row) {
				result.PRD = strings.TrimSpace(row[idx])
			}
			if idx, ok := colIndices["nssf"]; ok && idx < len(row) {
				nssf := strings.TrimSpace(row[idx])
				if nssf != "" {
					result.NSSF = &nssf
				}
			}
			if idx, ok := colIndices["matched name"]; ok && idx < len(row) {
				matchedName := strings.TrimSpace(row[idx])
				if matchedName != "" {
					result.MatchedName = &matchedName
				}
			}
			if idx, ok := colIndices["similarity score"]; ok && idx < len(row) {
				if score, err := strconv.ParseFloat(strings.TrimSpace(row[idx]), 64); err == nil {
					result.SimilarityScore = score
				}
			}
			if idx, ok := colIndices["match quality"]; ok && idx < len(row) {
				result.MatchQuality = strings.TrimSpace(row[idx])
			}
			if idx, ok := colIndices["priority"]; ok && idx < len(row) {
				if priority, err := strconv.Atoi(strings.TrimSpace(row[idx])); err == nil {
					result.Priority = priority
				}
			}
			if idx, ok := colIndices["guidance comments"]; ok && idx < len(row) {
				result.GuidanceComments = strings.TrimSpace(row[idx])
			}
			if idx, ok := colIndices["paye_nssfic"]; ok && idx < len(row) {
				nssfic := strings.TrimSpace(row[idx])
				if nssfic != "" {
					result.NSSFIC = &nssfic
				}
			}
			if idx, ok := colIndices["paye serial"]; ok && idx < len(row) {
				if serial, err := strconv.ParseInt(strings.TrimSpace(row[idx]), 10, 64); err == nil {
					serialInt := int(serial)
					result.PayeSerial = &serialInt
				}
			}
			if idx, ok := colIndices["nssf_file_nssfic"]; ok && idx < len(row) {
				matchedNssfic := strings.TrimSpace(row[idx])
				if matchedNssfic != "" {
					result.MatchedNSSFIC = &matchedNssfic
				}
			}
			if idx, ok := colIndices["nssf_serial"]; ok && idx < len(row) {
				if serial, err := strconv.ParseInt(strings.TrimSpace(row[idx]), 10, 64); err == nil {
					serialInt := int(serial)
					result.NSSFSerial = &serialInt
				}
			}
			if idx, ok := colIndices["nssf_period"]; ok && idx < len(row) {
				nssfPeriod := strings.TrimSpace(row[idx])
				if nssfPeriod != "" {
					result.NSSFPeriod = &nssfPeriod
				}
			}

			// Store all columns in additional fields for completeness
			for j, cellValue := range row {
				if j < len(headerRow) {
					result.AdditionalFields[headerRow[j]] = cellValue
				}
			}

			allResults = append(allResults, result)
		}
	}

	log.Printf("Read %d match results from Excel file", len(allResults))
	return allResults, nil
}

// aggregateByMatchedNSSFIC - Aggregate results by MatchedNSSFIC or PAYE_NSSFIC as fallback (implements sum.txt SQL logic)
func AggregateByMatchedNSSFIC(results []models.MatchResult) []models.AggregatedResult {
	groupedResults := make(map[string]*models.AggregatedResult)

	for _, result := range results {
		// Use MatchedNSSFIC as the grouping key, fallback to PAYE_NSSFIC if empty (this matches the SQL GROUP BY NSSFFIC)
		groupKey := ""
		if result.MatchedNSSFIC != nil && *result.MatchedNSSFIC != "" {
			groupKey = *result.MatchedNSSFIC
		} else if result.NSSFIC != nil && *result.NSSFIC != "" {
			// Use PAYE_NSSFIC as fallback when MatchedNSSFIC is empty
			groupKey = *result.NSSFIC
		} else {
			// Skip records without any NSSFIC
			continue
		}

		if groupedResults[groupKey] == nil {
			groupedResults[groupKey] = &models.AggregatedResult{
				NSSFFIC:     groupKey,
				TotalGross:  0,
				RecordCount: 0,
			}
		}

		group := groupedResults[groupKey]

		// Aggregate gross amounts (only valid numeric values)
		if result.Gross != "" {
			if grossValue, err := strconv.ParseFloat(result.Gross, 64); err == nil && grossValue > 0 {
				group.TotalGross += grossValue
			}
		}

		// Take MIN(NAME) - use the first non-empty name encountered
		if group.Name == "" && result.Name != "" {
			group.Name = result.Name
		}

		// Take MIN(PRD) - use the first non-empty PRD encountered
		if group.PRD == "" && result.PRD != "" {
			group.PRD = result.PRD
		}

		// Count records in this group
		group.RecordCount++
	}

	// Convert map to slice
	var aggregatedResults []models.AggregatedResult
	for _, result := range groupedResults {
		// Format total gross as string to match Excel output
		result.TotalGrossFormatted = FormatNumber(result.TotalGross)
		aggregatedResults = append(aggregatedResults, *result)
	}

	// Sort by NSSFFIC for consistent output
	sort.Slice(aggregatedResults, func(i, j int) bool {
		return aggregatedResults[i].NSSFFIC < aggregatedResults[j].NSSFFIC
	})

	log.Printf("Aggregated %d match results into %d groups by NSSFFIC (using PAYE_NSSFIC as fallback)", len(results), len(aggregatedResults))
	return aggregatedResults
}

// writeAggregatedResultsToExcel - Write aggregated results to Excel file
func WriteAggregatedResultsToExcel(results []models.AggregatedResult, outputFilePath string) error {
	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Set headers matching the SQL output structure
	headers := []string{
		"NSSFFIC",
		"TOTAL_GROSS",
		"NAME",
		"PRD",
		"RECORD_COUNT",
	}

	// Write headers
	for i, header := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(sheetName, col+"1", header)
	}

	// Write data rows
	for i, result := range results {
		rowNum := i + 2 // Start from row 2 (after headers)

		f.SetCellValue(sheetName, "A"+strconv.Itoa(rowNum), result.NSSFFIC)
		f.SetCellValue(sheetName, "B"+strconv.Itoa(rowNum), result.TotalGrossFormatted)
		f.SetCellValue(sheetName, "C"+strconv.Itoa(rowNum), result.Name)
		f.SetCellValue(sheetName, "D"+strconv.Itoa(rowNum), result.PRD)
		f.SetCellValue(sheetName, "E"+strconv.Itoa(rowNum), result.RecordCount)
	}

	// Set column widths for better readability
	columnWidths := map[string]float64{
		"A": 20, // NSSFFIC
		"B": 15, // TOTAL_GROSS
		"C": 30, // NAME
		"D": 12, // PRD
		"E": 12, // RECORD_COUNT
	}

	for col, width := range columnWidths {
		f.SetColWidth(sheetName, col, col, width)
	}

	return f.SaveAs(outputFilePath)
}

// aggregateMatchResults - Main aggregation function that orchestrates the process
func AggregateMatchResults(matchFilePath, outputFilePath string) error {
	log.Printf("Starting aggregation of match results...")

	// Read match results from Excel
	results, err := ReadMatchResultsFromExcel(matchFilePath)
	if err != nil {
		return fmt.Errorf("error reading match results: %v", err)
	}

	log.Printf("Read %d match results for aggregation", len(results))

	// Aggregate by MatchedNSSFIC or PAYE_NSSFIC as fallback (implements SQL logic from sum.txt)
	aggregatedResults := AggregateByMatchedNSSFIC(results)

	log.Printf("Aggregated into %d groups", len(aggregatedResults))

	// Write aggregated results to Excel
	if err := WriteAggregatedResultsToExcel(aggregatedResults, outputFilePath); err != nil {
		return fmt.Errorf("error writing aggregated results: %v", err)
	}

	log.Printf("Aggregation completed successfully. Results saved to: %s", outputFilePath)
	return nil
}

// performFixMatch - Main function to perform fix matching between aggregated PAYE and NSSF data
func PerformFixMatch(aggregatedFilePath, nssfFilePath, outputFilePath string) error {
	log.Printf("Starting fix match processing...")

	// Read aggregated PAYE results
	aggregatedResults, err := ReadAggregatedResultsFromExcel(aggregatedFilePath)
	if err != nil {
		return fmt.Errorf("error reading aggregated results: %v", err)
	}
	log.Printf("Read %d aggregated PAYE results", len(aggregatedResults))

	// Read NSSF adjustment data
	nssfData, err := ReadNSSFAdjustmentDataFromExcel(nssfFilePath)
	if err != nil {
		return fmt.Errorf("error reading NSSF adjustment data: %v", err)
	}
	log.Printf("Read %d NSSF adjustment records", len(nssfData))

	// Perform the fix matching logic
	fixMatchResults := PerformFixMatchingLogic(aggregatedResults, nssfData)

	log.Printf("Generated %d fix match results", len(fixMatchResults))

	// Write results to Excel
	if err := WriteFixMatchResultsToExcel(fixMatchResults, outputFilePath); err != nil {
		return fmt.Errorf("error writing fix match results: %v", err)
	}

	log.Printf("Fix match processing completed successfully. Results saved to: %s", outputFilePath)
	return nil
}

// readAggregatedResultsFromExcel - Read aggregated PAYE results from Excel file
func ReadAggregatedResultsFromExcel(filePath string) ([]models.AggregatedResult, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening Excel file: %v", err)
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("error reading rows: %v", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("no data rows found in aggregated results file")
	}

	var results []models.AggregatedResult

	// Parse header row to find column indices
	headerRow := rows[0]
	colIndices := make(map[string]int)

	for i, header := range headerRow {
		colIndices[strings.ToLower(strings.TrimSpace(header))] = i
	}

	// Parse data rows
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}

		result := models.AggregatedResult{}

		// Extract NSSFFIC
		if idx, ok := colIndices["nssffic"]; ok && idx < len(row) {
			result.NSSFFIC = strings.TrimSpace(row[idx])
		}

		// Extract TOTAL_GROSS
		if idx, ok := colIndices["total_gross"]; ok && idx < len(row) {
			grossStr := strings.TrimSpace(row[idx])
			if grossValue, err := strconv.ParseFloat(grossStr, 64); err == nil {
				result.TotalGross = grossValue
				result.TotalGrossFormatted = grossStr
			}
		}

		// Extract NAME
		if idx, ok := colIndices["name"]; ok && idx < len(row) {
			result.Name = strings.TrimSpace(row[idx])
		}

		// Extract PRD
		if idx, ok := colIndices["prd"]; ok && idx < len(row) {
			result.PRD = strings.TrimSpace(row[idx])
		}

		// Extract RECORD_COUNT
		if idx, ok := colIndices["record_count"]; ok && idx < len(row) {
			if count, err := strconv.Atoi(strings.TrimSpace(row[idx])); err == nil {
				result.RecordCount = count
			}
		}

		// Only add if NSSFFIC is present
		if result.NSSFFIC != "" {
			results = append(results, result)
		}
	}

	log.Printf("Read %d aggregated results from Excel file", len(results))
	return results, nil
}

// readNSSFAdjustmentDataFromExcel - Read NSSF adjustment data from Excel file
func ReadNSSFAdjustmentDataFromExcel(filePath string) ([]models.NSSFAdjustmentRecord, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening Excel file: %v", err)
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("error reading rows: %v", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("no data rows found in NSSF adjustment file")
	}

	var records []models.NSSFAdjustmentRecord

	// Parse header row to find column indices
	headerRow := rows[0]
	colIndices := make(map[string]int)

	for i, header := range headerRow {
		colIndices[strings.ToLower(strings.TrimSpace(header))] = i
	}

	log.Printf("NSSF file headers: %v", headerRow)

	// Parse data rows
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}

		record := models.NSSFAdjustmentRecord{}

		// Extract NAME - try multiple possible column names
		for _, nameCol := range []string{"name", "schedule_name", "schedulename", "employee_name", "employeename"} {
			if idx, ok := colIndices[nameCol]; ok && idx < len(row) {
				record.Name = strings.TrimSpace(row[idx])
				break
			}
		}

		// Extract GROSS - try multiple possible column names
		for _, grossCol := range []string{"gross", "amount", "total_gross", "salary"} {
			if idx, ok := colIndices[grossCol]; ok && idx < len(row) {
				record.Gross = strings.TrimSpace(row[idx])
				break
			}
		}

		// Extract PRD - try multiple possible column names
		for _, prdCol := range []string{"prd", "period", "pay_period", "month"} {
			if idx, ok := colIndices[prdCol]; ok && idx < len(row) {
				record.PRD = strings.TrimSpace(row[idx])
				break
			}
		}

		// Extract NSSFFIC - try multiple possible column names
		for _, nssficCol := range []string{"nssffic", "nssf_ic", "nssfic", "nssf_number", "nssf_no"} {
			if idx, ok := colIndices[nssficCol]; ok && idx < len(row) {
				record.NSSFFIC = strings.TrimSpace(row[idx])
				break
			}
		}

		// Only add if at least NSSFFIC is present (or create one if we have name + period)
		if record.NSSFFIC != "" || (record.Name != "" && record.PRD != "") {
			// If NSSFFIC is missing but we have name and period, create a synthetic one
			if record.NSSFFIC == "" && record.Name != "" && record.PRD != "" {
				record.NSSFFIC = fmt.Sprintf("SYNTH_%s_%s", strings.ReplaceAll(record.Name, " ", "_"), record.PRD)
			}
			records = append(records, record)
		}
	}

	log.Printf("Read %d NSSF adjustment records from Excel file", len(records))
	return records, nil
}

// performFixMatchingLogic - Core logic implementing the SQL query from fixm.txt
func PerformFixMatchingLogic(aggregatedResults []models.AggregatedResult, nssfData []models.NSSFAdjustmentRecord) []models.FixMatchResult {
	var results []models.FixMatchResult

	// Build index for faster NSSF lookups
	nssfIndex := make(map[string][]models.NSSFAdjustmentRecord)
	for _, nssf := range nssfData {
		if nssf.NSSFFIC != "" {
			nssfIndex[nssf.NSSFFIC] = append(nssfIndex[nssf.NSSFFIC], nssf)
		}
	}

	
	processed := 0

	for _, aggregated := range aggregatedResults {
		// Find best NSSF match for this aggregated result
		bestMatch := FindBestNSSFMatch(aggregated, nssfData, nssfIndex)

		result := models.FixMatchResult{
			NSSFFIC:             aggregated.NSSFFIC,
			TotalGross:          aggregated.TotalGross,
			TotalGrossFormatted: aggregated.TotalGrossFormatted,
			PayeName:            aggregated.Name,
			PRD:                 aggregated.PRD,
			RecordCount:         aggregated.RecordCount,
		}

		if bestMatch != nil {
			result.NSSFName = &bestMatch.Name
			result.NSSFGross = &bestMatch.Gross
			result.NSSFPRD = &bestMatch.PRD
			result.NSSFNSSFFIC = &bestMatch.NSSFFIC
		}

		// Calculate name similarity score
		if bestMatch != nil && aggregated.Name != "" && bestMatch.Name != "" {
			result.NameSimilarityScore = CalculateSimilarity(
				NormalizeName(aggregated.Name),
				NormalizeName(bestMatch.Name),
			)
		} else {
			result.NameSimilarityScore = 0.0
		}

		// Determine match status
		result.MatchStatus = DetermineMatchStatus(aggregated, bestMatch, result.NameSimilarityScore)

		results = append(results, result)

		processed++
	}

	return results
}

// findBestNSSFMatch - Find the best NSSF match for an aggregated PAYE result
func FindBestNSSFMatch(aggregated models.AggregatedResult, nssfData []models.NSSFAdjustmentRecord, nssfIndex map[string][]models.NSSFAdjustmentRecord) *models.NSSFAdjustmentRecord {
	// Priority 1: Exact NSSFFIC + PRD match
	if candidates, exists := nssfIndex[aggregated.NSSFFIC]; exists {
		for _, candidate := range candidates {
			if candidate.PRD == aggregated.PRD {
				return &candidate
			}
		}
	}

	// Priority 2: NSSFFIC match + 95%+ name similarity
	if candidates, exists := nssfIndex[aggregated.NSSFFIC]; exists {
		for _, candidate := range candidates {
			if aggregated.Name != "" && candidate.Name != "" {
				similarity := CalculateSimilarity(
					NormalizeName(aggregated.Name),
					NormalizeName(candidate.Name),
				)
				if similarity >= 0.95 {
					return &candidate
				}
			}
		}
	}

	// Priority 3: PRD match + 95%+ name similarity
	for _, candidate := range nssfData {
		if candidate.PRD == aggregated.PRD && aggregated.Name != "" && candidate.Name != "" {
			similarity := CalculateSimilarity(
				NormalizeName(aggregated.Name),
				NormalizeName(candidate.Name),
			)
			if similarity >= 0.95 {
				return &candidate
			}
		}
	}

	// No match found
	return nil
}

// determineMatchStatus - Determine match status based on matching criteria
func DetermineMatchStatus(aggregated models.AggregatedResult, nssfMatch *models.NSSFAdjustmentRecord, nameSimilarity float64) string {
	if nssfMatch == nil {
		return "Missing in mubs_nssf_adj_sql"
	}

	// Complete exact match
	if aggregated.NSSFFIC == nssfMatch.NSSFFIC && aggregated.PRD == nssfMatch.PRD {
		return "Complete exact match"
	}

	// NSSFFIC match, PRD differs but names 95%+ similar
	if aggregated.NSSFFIC == nssfMatch.NSSFFIC && aggregated.PRD != nssfMatch.PRD && nameSimilarity >= 0.95 {
		return "NSSFFIC match, PRD differs but names 95%+ similar"
	}

	// NSSFFIC match, PRD differs
	if aggregated.NSSFFIC == nssfMatch.NSSFFIC && aggregated.PRD != nssfMatch.PRD {
		return "NSSFFIC match, PRD differs, names not similar enough"
	}

	// PRD exact match, NSSFFIC differs
	if aggregated.NSSFFIC != nssfMatch.NSSFFIC && aggregated.PRD == nssfMatch.PRD {
		return "PRD exact match, NSSFFIC differs"
	}

	// Names 95%+ similar, but keys differ
	if nameSimilarity >= 0.95 {
		return "Names 95%+ similar, but keys differ"
	}

	// No significant match
	return "No significant match"
}

// writeFixMatchResultsToExcel - Write fix match results to Excel file
func WriteFixMatchResultsToExcel(results []models.FixMatchResult, outputFilePath string) error {
	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Set headers matching the SQL output structure
	headers := []string{
		"NSSFFIC", "TOTAL_GROSS", "PAYE_NAME", "PRD", "RECORD_COUNT",
		"NSSF_NAME", "NSSF_GROSS", "NSSF_PRD", "NSSF_NSSFFIC",
		"NAME_SIMILARITY_SCORE", "MATCH_STATUS",
	}

	// Write headers
	for i, header := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(sheetName, col+"1", header)
	}

	// Write data rows
	for i, result := range results {
		rowNum := i + 2 // Start from row 2 (after headers)

		f.SetCellValue(sheetName, "A"+strconv.Itoa(rowNum), result.NSSFFIC)
		f.SetCellValue(sheetName, "B"+strconv.Itoa(rowNum), result.TotalGrossFormatted)
		f.SetCellValue(sheetName, "C"+strconv.Itoa(rowNum), result.PayeName)
		f.SetCellValue(sheetName, "D"+strconv.Itoa(rowNum), result.PRD)
		f.SetCellValue(sheetName, "E"+strconv.Itoa(rowNum), result.RecordCount)

		if result.NSSFName != nil {
			f.SetCellValue(sheetName, "F"+strconv.Itoa(rowNum), *result.NSSFName)
		}
		if result.NSSFGross != nil {
			f.SetCellValue(sheetName, "G"+strconv.Itoa(rowNum), *result.NSSFGross)
		}
		if result.NSSFPRD != nil {
			f.SetCellValue(sheetName, "H"+strconv.Itoa(rowNum), *result.NSSFPRD)
		}
		if result.NSSFNSSFFIC != nil {
			f.SetCellValue(sheetName, "I"+strconv.Itoa(rowNum), *result.NSSFNSSFFIC)
		}

		f.SetCellValue(sheetName, "J"+strconv.Itoa(rowNum), result.NameSimilarityScore)
		f.SetCellValue(sheetName, "K"+strconv.Itoa(rowNum), result.MatchStatus)
	}

	// Set column widths for better readability
	columnWidths := map[string]float64{
		"A": 20, // NSSFFIC
		"B": 15, // TOTAL_GROSS
		"C": 30, // PAYE_NAME
		"D": 12, // PRD
		"E": 12, // RECORD_COUNT
		"F": 30, // NSSF_NAME
		"G": 15, // NSSF_GROSS
		"H": 12, // NSSF_PRD
		"I": 20, // NSSF_NSSFFIC
		"J": 20, // NAME_SIMILARITY_SCORE
		"K": 40, // MATCH_STATUS
	}

	for col, width := range columnWidths {
		f.SetColWidth(sheetName, col, col, width)
	}

	return f.SaveAs(outputFilePath)
}
