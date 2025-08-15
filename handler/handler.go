package handler

import (
	"encoding/json"
	"net/http"
	"portfolio-mgmt/service"
)

type Handler struct {
	Service *service.PortfolioService
}

func NewHandler(sc *service.PortfolioService) Handler {
	return Handler{Service: sc}
}
func (hand *Handler) AddTrade(w http.ResponseWriter, r *http.Request) {
	var reqBody service.AddTradeType
	err := json.NewDecoder(r.Body).Decode(&reqBody)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Invalid Json")) // convertiong string to bytes
		return
	}
	err = hand.Service.AddTrade(reqBody)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": err.Error(),
		})
	}
}

func (hand *Handler) GetPortfolio(w http.ResponseWriter, r *http.Request) {
	stocks := hand.Service.GetPortfolio()
	json.NewEncoder(w).Encode(map[string][]service.StockArrayType{
		"stocks": stocks,
	})
}

func (hand *Handler) GetPnl(w http.ResponseWriter, r *http.Request) {
	pnl := hand.Service.Pnl()
	json.NewEncoder(w).Encode(map[string]float64{
		"pnl": pnl,
	})
}
