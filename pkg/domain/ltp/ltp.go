package ltp

// Represents the Last Traded Price data structure for a trading pair.
type PairLTP struct {
	Pair      string  `json:"pair"`
	Amount    float64 `json:"amount"`
	Timestamp int64   `json:"timestamp"`
}
