package responseHelper

import (
	"encoding/json"
	"net/http"
)

func ResponseStatusChecker(w http.ResponseWriter, data []byte) {
	_, err := w.Write(data)
	if err != nil {
		return
	}
}

func WriteResponse(w http.ResponseWriter, status int, data any) {
	marshalResponse, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		ResponseStatusChecker(w, []byte("{ \"error\": \"500 - Internal Server Error\" }"))
		return
	}

	w.WriteHeader(status)
	ResponseStatusChecker(w, marshalResponse)
}
