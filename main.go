package main

import (
	"fmt"
	"net/http"
	"portfolio-mgmt/handler"
	"portfolio-mgmt/models"
	"portfolio-mgmt/service"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()
	mp := make(map[string]models.Portfolio)
	service := service.NewService(mp)
	handler := handler.NewHandler(service)
	router.HandleFunc("/add-trade", handler.AddTrade).Methods("POST")
	router.HandleFunc("/pnl", handler.GetPnl)
	router.HandleFunc("/portfolio", handler.GetPortfolio)
	fmt.Println("starting server at port 3000")
	err := http.ListenAndServe(":3000", router)
	if err != nil {
		fmt.Println("error starting the server", err)
	}
}
