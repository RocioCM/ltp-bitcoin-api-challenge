package LTPHandler

import (
	"go-project/pkg/domain/ltp"
	"net/http"
)

func GetAllBitcoinLTP() ([]ltp.PairLTP, int) {
	return []ltp.PairLTP{}, http.StatusOK
}

func GetBitcoinPairLTP(pair string) (*ltp.PairLTP, int) {
	return &ltp.PairLTP{}, http.StatusOK
}
