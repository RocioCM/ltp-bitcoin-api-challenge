package constants

import "go-project/pkg/useCases/Helpers/envHelper"

var (
	PORT      = envHelper.GetEnv("PORT", "8080")
	BASE_PATH = "/api/v1"
)
