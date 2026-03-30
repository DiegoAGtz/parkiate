package api

// ErrorDetail represents the inner error object in API responses.
type ErrorDetail struct {
	Code    string `json:"code" example:"invalid_input"`
	Message string `json:"message" example:"email is required"`
}

// ErrorResponse is the standard API error envelope.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}
