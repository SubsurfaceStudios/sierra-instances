package responses

// Meta-information about an API response, primarily concerning pagination.
// This provides the client with information they can use for additional
// requests, such as moving to the next page in the image feed.
type MetaInfo struct {
	// The page of results that this response refers to.
	Page int `json:"Page,omitempty"`

	// The number of results contained in any given page of this endpoint.
	PerPage int `json:"PerPage,omitempty"`

	// The total number of results obtainable by this endpoint.
	// This should be less than or equal to (TotalPages * PerPage)
	Total int `json:"Total,omitempty"`

	// The total number of pages obtainable by this endpoint.
	// This will normally be equal to ceil(Total / PerPage).
	TotalPages int `json:"TotalPages,omitempty"`
}
