package model

type ResponseError struct {
	Error string `json:"message"`
}

func NewResponseError(message *string) *ResponseError {
	return &ResponseError{Error: *message}
}
