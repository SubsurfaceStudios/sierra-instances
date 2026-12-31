package responses

// The standard format for all responses from any Sierra API service
type Response struct {
	// Used to quickly determine whether or not a request succeeded.
	Success bool `json:"Success"`

	// The actual data returned by the request, usually only on success.
	Data any `json:"Data,omitempty"`

	// A list of errors experienced by the request. This can be used by, for
	// example, a login form, to show all of the issues at once, rather than
	// forcing the user to fix them one-by-one.
	Errors []ErrorInfo `json:"Errors,omitempty"`

	// Meta-information about the response, primarily concerning pagination.
	// This provides the client with information they can use for additional
	// requests, such as moving to the next page in the image feed.
	Meta *MetaInfo `json:"Meta,omitempty"`
}

func OK(data any) *Response {
	return &Response{
		Success: true,
		Data:    data,
	}
}

func PagedOK(data any, meta *MetaInfo) *Response {
	return &Response{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
}

func Fail(errors []ErrorInfo) *Response {
	return &Response{
		Success: false,
		Errors:  errors,
	}
}

func InternalError() *Response {
	return &Response{
		Success: false,
		Errors: []ErrorInfo{
			{
				Code:    "internal_server_error",
				Message: "An internal server error occurred, and we were unable to fulfill your request.",
			},
		},
	}
}
