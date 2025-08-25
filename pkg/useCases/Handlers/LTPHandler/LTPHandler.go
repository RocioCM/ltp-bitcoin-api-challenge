package LTPHandler

import (
	"encoding/json"
	"fmt"
	"go-project/pkg/constants"
	"go-project/pkg/domain/ltp"
	"go-project/pkg/useCases/Helpers/requestHelper"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var krakenPairMap = map[string]string{
	"BTC/USD": "XXBTZUSD",
	"BTC/CHF": "XBTCHF",
	"BTC/EUR": "XXBTZEUR",
}

type Metrics struct {
	C []string `json:"c"`
}

type krakenTickerResponse struct {
	Error  []string           `json:"error"`
	Result map[string]Metrics `json:"result"`
}

func getLTPFromKraken(pairs []string) ([]ltp.PairLTP, int) {
	// Parse Kraken pairs
	var krakenPairs []string
	for _, p := range pairs {
		if v, ok := krakenPairMap[p]; ok {
			krakenPairs = append(krakenPairs, v)
		}
	}
	if len(krakenPairs) == 0 {
		return nil, http.StatusBadRequest
	}

	// Request Pairs from Kraken API
	url := fmt.Sprintf(constants.KRAKEN_API_URL+"?pair=%s", strings.Join(krakenPairs, ","))
	body, status := requestHelper.GetRequest(url)
	if status != http.StatusOK {
		return nil, status
	}

	// Parse Kraken response
	var krakenResp krakenTickerResponse
	if err := json.Unmarshal(body, &krakenResp); err != nil {
		return nil, http.StatusInternalServerError
	}
	if len(krakenResp.Error) > 0 {
		return nil, http.StatusBadGateway
	}

	// Format API response
	timestamp := time.Now().Format(time.RFC3339)
	var result []ltp.PairLTP
	for _, p := range pairs {
		kPair, ok := krakenPairMap[p]
		if !ok {
			continue
		}

		priceStr := krakenResp.Result[kPair].C[0]
		priceFloat, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			return nil, http.StatusInternalServerError
		}

		result = append(result, ltp.PairLTP{
			Pair:      p,
			Amount:    priceFloat,
			Timestamp: timestamp,
		})
	}

	return result, http.StatusOK
}

func GetAllBitcoinLTP() (map[string][]ltp.PairLTP, int) {
	pairs := []string{"BTC/CHF", "BTC/EUR", "BTC/USD"}
	ltps, status := getLTPFromKraken(pairs)

	return map[string][]ltp.PairLTP{"ltp": ltps}, status
}

func GetBitcoinPairLTP(pair string) (map[string]ltp.PairLTP, int) {
	// Validate and format the pair
	formattedPair := strings.ToUpper(strings.ReplaceAll(pair, "-", "/"))
	if _, ok := krakenPairMap[formattedPair]; !ok {
		return nil, http.StatusBadRequest
	}

	// Request LTP from Kraken API
	pairs := []string{formattedPair}
	ltps, status := getLTPFromKraken(pairs)
	if status != http.StatusOK {
		return nil, status
	}

	return map[string]ltp.PairLTP{"ltp": ltps[0]}, status
}
