package web

import (
	"encoding/json"
	"net/http"

	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/dkasemodel/account/src/infra/shared/model"
)

const (
	ContentTypeHeader = "Content-Type"
	ContentTypeJSON   = "application/json"
	LocationHeader    = "Location"
)

// WriteJsonResponse writes body as JSON with the given status code. When
// location is not empty it is sent as the Location header, which identifies
// the resource a 201 Created response refers to.
func WriteJsonResponse(resp http.ResponseWriter, statusCode int, body any, location string) {
	resp.Header().Set(ContentTypeHeader, ContentTypeJSON)
	if location != "" {
		resp.Header().Set(LocationHeader, location)
	}
	resp.WriteHeader(statusCode)
	json.NewEncoder(resp).Encode(body)
}

func WriteErrorResponse(resp http.ResponseWriter, statusCode int, err error) {
	resp.Header().Set(ContentTypeHeader, ContentTypeJSON)
	resp.WriteHeader(statusCode)
	if encErr := json.NewEncoder(resp).Encode(model.ResponseError{Error: err.Error()}); encErr != nil {
		logging.Error("%v", encErr)
	}
}
