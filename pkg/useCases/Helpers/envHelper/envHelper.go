package envHelper

import "os"

// getEnv retrieves the value of the environment variable named by the key.
// If the variable is not set, it returns the default value if provided, or an empty string if no default is specified.
func GetEnv(key string, defaultValue ...string) string {
	value := os.Getenv(key)
	if value != "" {
		// If the environment variable is set, return its value
		return value
	}
	if len(defaultValue) > 0 {
		// If the environment variable is not set, return the default value if provided
		return defaultValue[0]
	}
	// If the environment variable is not set and no default value is provided, return an empty string
	return ""
}
