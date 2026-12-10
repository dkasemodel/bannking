package model

type ResponseError struct {
	Error string `json:"error"`
}

func NewResponseError(message *string) *ResponseError {
	return &ResponseError{Error: *message}
}
