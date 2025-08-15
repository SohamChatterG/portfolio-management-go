package service

import (
	"errors"
	"portfolio-mgmt/models"
)

type StockArrayType struct {
	StockTicker string
	Price       float64
	Quantity    int
}
type AddTradeType struct {
	Qty    int
	Price  float64
	Ticker string
	Type   string
}
type PortfolioService struct {
	mp        map[string]models.Portfolio
	userAmout float64
}

func NewService(mpInput map[string]models.Portfolio) *PortfolioService {
	return &PortfolioService{
		mp:        mpInput,
		userAmout: 10000.0,
	}
}
func (ps *PortfolioService) AddTrade(data AddTradeType) error {
	qty := data.Qty
	stockPrice := data.Price
	stockTicker := data.Ticker
	if data.Type == "BUY" {
		_, exists := ps.mp[stockTicker]
		if ps.userAmout < (stockPrice)*float64(qty) {
			return errors.New("No availabale balance")
		}
		if exists {

			var newQty int = data.Qty + ps.mp[stockTicker].Qty
			var newAvg float64 = (ps.mp[stockTicker].Avg*float64(ps.mp[stockTicker].Qty) + (float64)(qty)*stockPrice) / (float64(ps.mp[stockTicker].Qty) + float64(qty))
			ps.mp[stockTicker] = models.Portfolio{
				Qty: newQty,
				Avg: newAvg,
			}

		} else {
			p := ps.mp[stockTicker]
			p.Avg = stockPrice
			p.Qty = qty
			ps.mp[stockTicker] = p
		}
		ps.userAmout -= stockPrice * float64(qty)
		return nil
	} else if data.Type == "SELL" {
		resp, exists := ps.mp[stockTicker]
		if !exists {
			return errors.New("Stock not bought")
		}
		if resp.Qty < qty {
			return errors.New("Not enough stocks to sell")
		}
		resp.Qty -= data.Qty
		ps.userAmout += stockPrice * float64(qty)
		if resp.Qty == 0 {
			delete(ps.mp, stockTicker)
		} else {
			ps.mp[stockTicker] = resp
		}
		return nil
	} else {
		return errors.New("Invalid Data Type")
	}
}

func (ps PortfolioService) GetPortfolio() []StockArrayType {
	var stocks []StockArrayType
	for stockTicker, stock := range ps.mp {
		temp := StockArrayType{
			StockTicker: stockTicker,
			Price:       stock.Avg,
			Quantity:    stock.Qty,
		}
		stocks = append(stocks, temp)
	}
	return stocks
}

func (ps PortfolioService) Pnl() float64 {
	const StockCurrentVal = 3000.0
	var pNl = 0.0
	for _, stock := range ps.mp {
		pNl += (StockCurrentVal - stock.Avg) * float64(stock.Qty)
	}
	return pNl
}
