package constants

import "go-project/pkg/useCases/Helpers/envHelper"

var (
	PORT = envHelper.GetEnv("PORT", "8080")
)

const (
	BASE_PATH      = "/api/v1"
	KRAKEN_API_URL = "https://api.kraken.com/0/public/Ticker" // Docs: https://docs.kraken.com/api/docs/rest-api/get-ticker-information
)
