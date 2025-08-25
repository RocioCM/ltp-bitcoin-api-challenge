package routes

import (
	"go-project/pkg/useCases/Handlers/LTPHandler"
	"go-project/pkg/useCases/Helpers/responseHelper"
	"net/http"

	"github.com/go-chi/chi"
)

func GetAllBitcoinLTP(w http.ResponseWriter, r *http.Request) {
	body, status := LTPHandler.GetAllBitcoinLTP()

	responseHelper.WriteResponse(w, status, body)
}

func GetBitcoinPairLTP(w http.ResponseWriter, r *http.Request) {
	pair := chi.URLParam(r, "pair")
	body, status := LTPHandler.GetBitcoinPairLTP(pair)

	responseHelper.WriteResponse(w, status, body)
}

func New() http.Handler {
	r := chi.NewRouter()

	r.Get("/ltp", GetAllBitcoinLTP)
	r.Get("/ltp/{pair}", GetBitcoinPairLTP)

	return r
}
