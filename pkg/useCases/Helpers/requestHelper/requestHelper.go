package requestHelper

import (
	"net/http"
)

func GetRequest(url string) (*http.Response, int) {
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")

	result, err := client.Do(req)
	if err != nil {
		return nil, http.StatusInternalServerError
	}
	return result, http.StatusOK
}
