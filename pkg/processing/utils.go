package processing

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"nssf-cli-tools/pkg/models"
)

// NSSFIC Generation Functions

// DateToExcelSerial converts various date formats to Excel serial number.
func DateToExcelSerial(input interface{}) int {
	if input == nil {
		return 0
	}

	// If input is already a number, assume it's an Excel serial date
	switch v := input.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		// Handle empty strings
		v = strings.TrimSpace(v)
		if v == "" {
			return 0
		}

		// A more comprehensive list of layouts to try
		layouts := []string{
			"01-02-06",
			"7/1/2020",
			// ISO and common technical formats
			"2006-01-02T15:04:05.000Z", "2006-01-02T15:04:05Z", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02",
			// Common local formats (DD/MM/YYYY and MM/DD/YYYY)
			"02/01/2006", "2/1/2006", "02-01-2006", "2-1-2006", "01/02/2006", "1/2/2006", "01-02-2006", "1-2-2006",
			// Short year formats
			"2/1/06", "02/01/06", "1/2/06", "01/02/06",
			// Formats with month names
			"02-Jan-2006", "2-Jan-2006", "Jan-02-2006", "Jan-2-2006", "January 2, 2006",
			// Reverse order
			"2006/01/02",
			"2006-01",
		}

		for _, layout := range layouts {
			if t, err := time.Parse(layout, v); err == nil {
				// Excel epoch: 1899-12-30 (day 1 = 1900-01-01)
				epoch := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
				diffDays := int(t.Sub(epoch).Hours() / 24)
				return diffDays
			}
		}

		// Try to parse as number string (might be Excel serial already)
		if val, err := strconv.ParseFloat(v, 64); err == nil {
			return int(val)
		}
	}

	return 0
}

// ExcelSerialToYYYYMM converts Excel serial date to YYYY-MM format
func ExcelSerialToYYYYMM(serial int) string {
	if serial <= 0 {
		return ""
	}

	// Convert Excel serial date to YYYY-MM
	epoch := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	date := epoch.AddDate(0, 0, serial)

	return fmt.Sprintf("%d-%02d", date.Year(), date.Month())
}

// ConvertPRDToSerial converts PRD format to Excel serial for NSSFIC calculation
func ConvertPRDToSerial(prd string) int {
	if prd == "" {
		return 0
	}

	// Handle YYYYMM format
	if len(prd) == 6 {
		year, _ := strconv.Atoi(prd[:4])
		month, _ := strconv.Atoi(prd[4:6])
		if year > 1900 && month >= 1 && month <= 12 {
			date := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
			return DateToExcelSerial(date.Format("2006-01-02"))
		}
	}

	// Handle YYYY-MM format
	if len(prd) == 7 && strings.Contains(prd, "-") {
		parts := strings.Split(prd, "-")
		if len(parts) == 2 {
			year, _ := strconv.Atoi(parts[0])
			month, _ := strconv.Atoi(parts[1])
			if year > 1900 && month >= 1 && month <= 12 {
				date := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
				return DateToExcelSerial(date.Format("2006-01-02"))
			}
		}
	}

	// Try direct conversion
	return DateToExcelSerial(prd)
}

// GenerateNSSFIC generates NSSFIC number from NSSF number and serial.
func GenerateNSSFIC(nssfNumber string, serial int) string {
	if nssfNumber == "" || serial <= 0 {
		return ""
	}
	nonNumericRegex := regexp.MustCompile(`[^0-9]+`)
	cleanedNSSF := nonNumericRegex.ReplaceAllString(nssfNumber, "")
	if cleanedNSSF == "" {
		return ""
	}
	nssfNum, err := strconv.ParseInt(cleanedNSSF, 10, 64)
	if err != nil {
		return ""
	}
	nssfic := nssfNum + int64(serial)
	return strconv.FormatInt(nssfic, 10)
}

// FormatNumber formats a number to avoid scientific notation and provides proper formatting
func FormatNumber(value interface{}) string {
	if value == nil {
		return ""
	}

	switch v := value.(type) {
	case float64:
		// Check if it's a whole number
		if v == math.Trunc(v) {
			return fmt.Sprintf("%.0f", v)
		}
		// For decimals, limit to 2 decimal places and avoid scientific notation
		return fmt.Sprintf("%.2f", v)
	case float32:
		if float64(v) == math.Trunc(float64(v)) {
			return fmt.Sprintf("%.0f", float64(v))
		}
		return fmt.Sprintf("%.2f", float64(v))
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case string:
		// Try to parse as number and reformat
		if val, err := strconv.ParseFloat(v, 64); err == nil {
			if val == math.Trunc(val) {
				return fmt.Sprintf("%.0f", val)
			}
			return fmt.Sprintf("%.2f", val)
		}
		return v
	default:
		str := fmt.Sprintf("%v", v)
		// Try to parse as number and reformat
		if val, err := strconv.ParseFloat(str, 64); err == nil {
			if val == math.Trunc(val) {
				return fmt.Sprintf("%.0f", val)
			}
			return fmt.Sprintf("%.2f", val)
		}
		return str
	}
}

func GetHeaderMappings() models.HeaderMap {
	return models.HeaderMap{
		NameColumns: []string{
			"name", "employeename", "employee_name", "schedule_name", "schedulename",
			"full_name", "fullname", "staff_name", "staffname", "worker_name", "workername",
		},
		GrossColumns: []string{
			"gross", "grosstotincome", "gross_total_income", "chargeableincome", "chargeable_income",
			"basicsalary", "basic_salary", "gross_pay", "grosspay", "total_income", "totalincome",
		},
		PeriodColumns: []string{
			"prd", "period", "employeefromdt", "employee_from_dt", "employeefromdate",
			"employee_from_date", "pay_period", "payperiod", "month", "year_month", "yearmonth",
			"period_start_date", "start_date", "date", "transaction_date",
		},
		NSSFColumns: []string{
			"nssf", "nssf_number", "nssfnumber", "nssf_no", "nssfno", "social_security_number",
			"socialsecuritynumber", "ssn", "insurance_number", "insurancenumber",
		},
	}
}

// Find matching column name from a list of possible names (case-insensitive)
func FindColumnName(headers map[string]interface{}, possibleNames []string) string {
	for _, possible := range possibleNames {
		for header := range headers {
			if strings.EqualFold(strings.TrimSpace(header), possible) {
				return header
			}
		}
	}
	return ""
}

// Convert date to period format (YYYYMM)
func ConvertDateToPeriod(dateStr string) string {
	if dateStr == "" {
		return ""
	}

	// Handle ISO format: 2020-12-01T00:00:00
	if strings.Contains(dateStr, "T") {
		if len(dateStr) >= 7 {
			year := dateStr[:4]
			month := dateStr[5:7]
			return year + month
		}
	}

	// Try to parse as date
	layouts := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"01/02/2006",
		"02/01/2006",
		"2006/01/02",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return fmt.Sprintf("%d%02d", t.Year(), t.Month())
		}
	}

	return ""
}

// === ENHANCED TOKEN MATCHING FUNCTIONS ===

// TokenizeAndNormalize splits a name into cleaned tokens
func TokenizeAndNormalize(name string) []string {
	if name == "" {
		return nil
	}

	// Convert to uppercase and clean
	cleaned := strings.ToUpper(strings.TrimSpace(name))

	// Remove common prefixes/suffixes
	prefixSuffixes := []string{"MR.", "MRS.", "MS.", "DR.", "JR.", "SR.", "III", "II", "IV", "MR", "MRS", "MS", "DR", "JR", "SR"}
	for _, fix := range prefixSuffixes {
		cleaned = strings.ReplaceAll(cleaned, " "+fix+" ", " ")
		cleaned = strings.ReplaceAll(cleaned, " "+fix, "")
		cleaned = strings.ReplaceAll(cleaned, fix+" ", "")
	}

	// Split by common delimiters and whitespace
	tokens := strings.FieldsFunc(cleaned, func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsNumber(c)
	})

	// Filter out empty tokens and single characters
	var result []string
	for _, token := range tokens {
		token = strings.TrimSpace(token)
		if len(token) >= 2 { // Keep tokens with 2+ characters
			result = append(result, token)
		}
	}

	return result
}

// CalculateTokenSimilarity compares two sets of tokens
func CalculateTokenSimilarity(tokens1, tokens2 []string) float64 {
	if len(tokens1) == 0 || len(tokens2) == 0 {
		return 0.0
	}

	// Check for exact token matches
	matches := 0
	totalTokens := len(tokens1) + len(tokens2)

	// Count exact matches
	for _, t1 := range tokens1 {
		for _, t2 := range tokens2 {
			if t1 == t2 {
				matches += 2 // Count the match for both sides
				break
			}
		}
	}

	if matches == 0 {
		return 0.0
	}

	// Calculate similarity based on matched tokens
	similarity := float64(matches) / float64(totalTokens)

	// Bonus for complete matches (all tokens from smaller set found)
	minLen := len(tokens1)
	if len(tokens2) < minLen {
		minLen = len(tokens2)
	}

	if matches/2 == minLen {
		similarity = similarity * 1.2 // 20% bonus for complete matches
		if similarity > 1.0 {
			similarity = 1.0
		}
	}

	return similarity
}

// === ORIGINAL MATCHING FUNCTIONS (ENHANCED) ===

// LevenshteinDistance calculates the Levenshtein distance between two strings
func LevenshteinDistance(str1, str2 string) int {
	len1, len2 := len(str1), len(str2)
	matrix := make([][]int, len2+1)

	// Initialize matrix
	for i := range matrix {
		matrix[i] = make([]int, len1+1)
		matrix[i][0] = i
	}
	for j := 0; j <= len1; j++ {
		matrix[0][j] = j
	}

	// Fill matrix
	for i := 1; i <= len2; i++ {
		for j := 1; j <= len1; j++ {
			if str2[i-1] == str1[j-1] {
				matrix[i][j] = matrix[i-1][j-1]
			} else {
				matrix[i][j] = min3(
					matrix[i-1][j-1]+1, // substitution
					matrix[i][j-1]+1,   // insertion
					matrix[i-1][j]+1,   // deletion
				)
			}
		}
	}

	return matrix[len2][len1]
}

// min3 returns the minimum of three integers
func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// CalculateSimilarity calculates similarity score between two strings (0-1, where 1 is perfect match)
func CalculateSimilarity(str1, str2 string) float64 {
	if str1 == "" || str2 == "" {
		return 0
	}

	// Normalize strings
	s1 := strings.TrimSpace(strings.ToUpper(str1))
	s2 := strings.TrimSpace(strings.ToUpper(str2))

	if s1 == s2 {
		return 1.0
	}

	maxLength := len(s1)
	if len(s2) > maxLength {
		maxLength = len(s2)
	}

	if maxLength == 0 {
		return 1.0
	}

	distance := LevenshteinDistance(s1, s2)
	return float64(maxLength-distance) / float64(maxLength)
}

// NormalizeName normalizes a name for better matching
func NormalizeName(name string) string {
	if name == "" {
		return ""
	}

	// Convert to uppercase and trim
	normalized := strings.TrimSpace(strings.ToUpper(name))

	// Replace multiple spaces/commas with single space
	re := regexp.MustCompile(`[,
	 ]+`)
	normalized = re.ReplaceAllString(normalized, " ")

	return strings.TrimSpace(normalized)
}

// GetMatchQuality determines match quality and priority based on similarity score
func GetMatchQuality(similarity float64) models.MatchQuality {
	switch {
	case similarity >= 0.95:
		return models.MatchQuality{"PERFECT_MATCH", 1, "PERFECT MATCH - Auto-approve"}
	case similarity >= 0.9:
		return models.MatchQuality{"EXCELLENT_MATCH", 1, "EXCELLENT MATCH - Quick verification recommended"}
	case similarity >= 0.8:
		return models.MatchQuality{"VERY_GOOD_MATCH", 2, "VERY GOOD MATCH - Brief review suggested"}
	case similarity >= 0.7:
		return models.MatchQuality{"GOOD_MATCH", 2, "GOOD MATCH - Review recommended"}
	case similarity >= 0.6:
		return models.MatchQuality{"FAIR_MATCH", 3, "FAIR MATCH - Careful review needed"}
	case similarity >= 0.5:
		return models.MatchQuality{"MODERATE_MATCH", 3, "MODERATE MATCH - Detailed verification required"}
	case similarity >= 0.4:
		return models.MatchQuality{"POOR_MATCH", 4, "POOR MATCH - Manual verification essential"}
	case similarity >= 0.3:
		return models.MatchQuality{"WEAK_MATCH", 4, "WEAK MATCH - Likely incorrect"}
	case similarity >= 0.2:
		return models.MatchQuality{"VERY_WEAK_MATCH", 5, "VERY WEAK MATCH - Probably wrong"}
	default:
		return models.MatchQuality{"EXTREMELY_POOR_MATCH", 5, "EXTREMELY POOR MATCH - Almost certainly incorrect"}
	}
}
