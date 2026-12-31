package responses

// Describes an error encountered by the API.
type ErrorInfo struct {
	// A consistent machine-readable error code used to uniquely
	// identify a given error. This should be in `snake_case,`
	// though clients should not depend on the capitalization
	// of this field when matching on it.
	Code string `json:"Code"`

	// A human-readable message, intended to be provided directly
	// to the end-user. For errors likely caused by user error
	// rather than a bug (for example, too short a password),
	// this should not include excessive technical details.
	Message string `json:"Message"`
}
