package models

import "time"

// Progress tracking structures
type ProcessingProgress struct {
	JobID          string        `json:"job_id"`
	Status         string        `json:"status"`   // "running", "completed", "error"
	Progress       float64       `json:"progress"` // 0-100
	ProcessedCount int           `json:"processed_count"`
	TotalCount     int           `json:"total_count"`
	StartTime      time.Time     `json:"start_time"`
	ElapsedSeconds int           `json:"elapsed_seconds"`
	EstimatedETA   int           `json:"estimated_eta_seconds"`
	CurrentStage   string        `json:"current_stage"`
	Message        string        `json:"message"`
	SampleResults  []MatchResult `json:"sample_results,omitempty"`
}

// MatchResult represents a matched record with NSSF data and NSSFIC generation
type MatchResult struct {
	Name             string                 `json:"name"`
	Gross            string                 `json:"gross,omitempty"`
	PRD              string                 `json:"prd,omitempty"`
	NSSF             *string                `json:"nssf"`
	MatchedName      *string                `json:"matched_name"`
	SimilarityScore  float64                `json:"similarity_score"`
	MatchQuality     string                 `json:"match_quality"`
	Priority         int                    `json:"priority"`
	GuidanceComments string                 `json:"guidance_comments"`
	NSSFIC           *string                `json:"nssfic,omitempty"`         // This is from PAYE PRD
	MatchedNSSFIC    *string                `json:"matched_nssfic,omitempty"` // This will be from the NSSF file's date
	PayeSerial       *int                   `json:"paye_serial,omitempty"`
	NSSFSerial       *int                   `json:"nssf_serial,omitempty"`
	NSSFPeriod       *string                `json:"nssf_period,omitempty"` // Period from NSSF file
	AdditionalFields map[string]interface{} `json:"additional_fields,omitempty"`
}

// NSSFRecord represents a record from the NSSF file with NSSFIC generation
type NSSFRecord struct {
	ScheduleName string `json:"schedule_name"`
	NSSFNumber   string `json:"nssf_number"`
	NSSFIC       string `json:"nssfic,omitempty"`
	Serial       int    `json:"serial,omitempty"`
	Period       string `json:"period,omitempty"`
}

// MatchQuality represents the quality assessment of a match
type MatchQuality struct {
	Quality  string `json:"quality"`
	Priority int    `json:"priority"`
	Guidance string `json:"guidance"`
}

// MatchStats holds statistics about the matching process
type MatchStats struct {
	TotalRecords     int `json:"total_records"`
	MatchedCount     int `json:"matched_count"`
	ExcellentMatches int `json:"excellent_matches"`
	GoodMatches      int `json:"good_matches"`
	FairMatches      int `json:"fair_matches"`
	PoorMatches      int `json:"poor_matches"`
	NoMatches        int `json:"no_matches"`
}

// API Response structures
type ProcessingResponse struct {
	Success     bool          `json:"success"`
	Message     string        `json:"message"`
	JobID       string        `json:"job_id,omitempty"`
	Data        []MatchResult `json:"data,omitempty"`
	Statistics  *MatchStats   `json:"statistics,omitempty"`
	DownloadURL string        `json:"download_url,omitempty"`
}

// AggregatedResult represents aggregated results grouped by NSSFFIC
type AggregatedResult struct {
	NSSFFIC             string  `json:"nssffic"`
	TotalGross          float64 `json:"total_gross"`
	TotalGrossFormatted string  `json:"total_gross_formatted"`
	Name                string  `json:"name"`
	PRD                 string  `json:"prd"`
	RecordCount         int     `json:"record_count"`
}

// NSSFAdjustmentRecord represents NSSF data for fix matching (from mubs_nssf_adj_sql)
type NSSFAdjustmentRecord struct {
	Name    string `json:"name"`
	Gross   string `json:"gross"`
	PRD     string `json:"prd"`
	NSSFFIC string `json:"nssffic"`
}

// FixMatchResult represents the result of fix matching between aggregated PAYE and NSSF data
type FixMatchResult struct {
	// Original aggregated PAYE data
	NSSFFIC             string  `json:"nssffic"`
	TotalGross          float64 `json:"total_gross"`
	TotalGrossFormatted string  `json:"total_gross_formatted"`
	PayeName            string  `json:"paye_name"`
	PRD                 string  `json:"prd"`
	RecordCount         int     `json:"record_count"`

	// Matched NSSF data
	NSSFName    *string `json:"nssf_name"`
	NSSFGross   *string `json:"nssf_gross"`
	NSSFPRD     *string `json:"nssf_prd"`
	NSSFNSSFFIC *string `json:"nssf_nssffic"`

	// Analysis
	NameSimilarityScore float64 `json:"name_similarity_score"`
	MatchStatus         string  `json:"match_status"`
}

// Header mapping for flexible column detection
type HeaderMap struct {
	NameColumns   []string
	GrossColumns  []string
	PeriodColumns []string
	NSSFColumns   []string
}
