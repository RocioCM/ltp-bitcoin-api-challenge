package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"

	"go-project/internal/server/routes"
)

// --- helpers ---

// registers a mock for any GET to Kraken Ticker with ?pair=...
func mockKrakenOK() func() {
	httpmock.Activate() // intercepts http.DefaultTransport (used by zero-value http.Client)
	re := regexp.MustCompile(`^https://api\.kraken\.com/0/public/Ticker\?pair=.*$`)

	payload := map[string]any{
		"error": []string{},
		"result": map[string]any{
			// Handler mapping:
			// "BTC/USD" -> "XXBTZUSD"
			// "BTC/CHF" -> "XBTCHF"
			// "BTC/EUR" -> "XXBTZEUR"
			"XBTCHF":   map[string]any{"c": []string{"49000.12"}},
			"XXBTZEUR": map[string]any{"c": []string{"50000.12"}},
			"XXBTZUSD": map[string]any{"c": []string{"52000.12"}},
		},
	}
	httpmock.RegisterRegexpResponder("GET", re, httpmock.NewJsonResponderOrPanic(200, payload))

	return httpmock.DeactivateAndReset
}

func mockKrakenErrorArray() func() {
	httpmock.Activate()
	re := regexp.MustCompile(`^https://api\.kraken\.com/0/public/Ticker\?pair=.*$`)
	payload := map[string]any{
		"error":  []string{"some-upstream-error"},
		"result": map[string]any{},
	}
	httpmock.RegisterRegexpResponder("GET", re, httpmock.NewJsonResponderOrPanic(200, payload))
	return httpmock.DeactivateAndReset
}

// --- tests ---

func Test_GetAllBitcoinLTP_OK(t *testing.T) {
	defer mockKrakenOK()()

	srv := routes.New()

	req := httptest.NewRequest(http.MethodGet, "/ltp", nil)
	rr := httptest.NewRecorder()

	srv.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var body struct {
		LTP []struct {
			Pair      string  `json:"pair"`
			Amount    float64 `json:"amount"`
			Timestamp string  `json:"timestamp"`
		} `json:"ltp"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))

	// Should return all 3 currencies (order not guaranteed)
	require.Len(t, body.LTP, 3)

	// Map to verify quickly
	got := map[string]float64{}
	for _, it := range body.LTP {
		got[it.Pair] = it.Amount
		require.NotEmpty(t, it.Timestamp) // the handler sets time.Now().Format(...)
	}

	require.InDelta(t, 49000.12, got["BTC/CHF"], 0.0001)
	require.InDelta(t, 50000.12, got["BTC/EUR"], 0.0001)
	require.InDelta(t, 52000.12, got["BTC/USD"], 0.0001)
}

func Test_GetBitcoinPairLTP_OK(t *testing.T) {
	defer mockKrakenOK()()

	srv := routes.New()

	// Note: the router defines /ltp/{pair}; it will accept "BTC-USD" and normalize it to "BTC/USD"
	req := httptest.NewRequest(http.MethodGet, "/ltp/BTC-USD", nil)
	rr := httptest.NewRecorder()

	srv.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var body struct {
		LTP struct {
			Pair      string  `json:"pair"`
			Amount    float64 `json:"amount"`
			Timestamp string  `json:"timestamp"`
		} `json:"ltp"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))

	require.Equal(t, "BTC/USD", body.LTP.Pair)
	require.InDelta(t, 52000.12, body.LTP.Amount, 0.0001)
	require.NotEmpty(t, body.LTP.Timestamp)
}

func Test_GetBitcoinPairLTP_InvalidPair_400(t *testing.T) {
	// This test doesn't use httpmock, so it can remain parallel
	t.Parallel()
	// No need for Kraken mock: the handler validates the pair before making requests
	srv := routes.New()

	req := httptest.NewRequest(http.MethodGet, "/ltp/FOO-BAR", nil)
	rr := httptest.NewRecorder()

	srv.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)
}

func Test_Kraken_ReturnsErrorArray_502(t *testing.T) {
	defer mockKrakenErrorArray()()

	srv := routes.New()

	req := httptest.NewRequest(http.MethodGet, "/ltp", nil)
	rr := httptest.NewRecorder()

	srv.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadGateway, rr.Code)
}
