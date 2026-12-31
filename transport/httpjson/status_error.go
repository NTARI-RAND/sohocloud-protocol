package httpjson

// HTTPStatusError is returned when the coordinator responds with a non-2xx
// HTTP status. When returned by Client, its diagnostic includes at most 4096
// bytes of the response body.
type HTTPStatusError struct {
	statusCode int
	message    string
}

// NewHTTPStatusError returns a status error with the supplied code and diagnostic.
// Consumers can use it to return typed errors from coordinator test fakes.
func NewHTTPStatusError(statusCode int, message string) *HTTPStatusError {
	return &HTTPStatusError{statusCode: statusCode, message: message}
}

func (e *HTTPStatusError) Error() string { return e.message }

// StatusCode returns the coordinator's HTTP response status code.
func (e *HTTPStatusError) StatusCode() int { return e.statusCode }
