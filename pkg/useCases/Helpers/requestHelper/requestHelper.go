package requestHelper

import (
	"io"
	"net/http"
)

func GetRequest(url string) ([]byte, int) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")

	// Use http.DefaultClient instead of creating a new client
	// This allows httpmock to intercept the requests in tests
	result, err := http.DefaultClient.Do(req)
	if err != nil || result == nil {
		return nil, http.StatusInternalServerError
	}

	defer result.Body.Close()
	body, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, http.StatusInternalServerError
	}

	return body, http.StatusOK
}
