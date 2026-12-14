package model

// IngestResult is a value snapshot for the last completed run. No publisher
// URLs, queries or raw provider errors belong in the Admin report.
type IngestResult struct {
	Outcome            string `json:"outcome"`
	Topics             int    `json:"topics"`
	FetchedEntries     int    `json:"fetched_entries"`
	FailedTopics       int    `json:"failed_topics"`
	EmptyTopics        int    `json:"empty_topics"`
	DegradedEmpty      int    `json:"degraded_empty_topics"`
	Failures           int    `json:"failures"`
	EngineWarningPages int    `json:"engine_warning_pages"`
	Recovered          int    `json:"recovered"`
	MetadataRequests   int    `json:"metadata_requests"`
	MetadataWarnings   int    `json:"metadata_warnings"`
	MetadataForbidden  int    `json:"metadata_forbidden"`
	MetadataLimited    int    `json:"metadata_rate_limited"`
	MetadataDeferred   int    `json:"metadata_deferred"`
	ImagesFilled       int    `json:"images_filled"`
	DatesFilled        int    `json:"dates_filled"`
}
