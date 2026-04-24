package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/godswillokokon/testGOapi/api"
	"github.com/godswillokokon/testGOapi/internal/tools"
	"github.com/gorilla/schema"
	log "github.com/sirupsen/logrus"
)

func GetCoinBalance(w http.ResponseWriter, r *http.Request) {
 var params = api.CoinBalanceParams{}
 var decoder *schema.Decoder = schema.NewDecoder()
 var err error
 err = decoder.Decode(&params, r.URL.Query())
 if err != nil {
	log.Error(err)
	api.RequestErrorHandler(w, err)
	return
 }

 var database tools.DatabaseInterface
 database, err = tools.NewDatabase()
 if err != nil {
	api.InternalErrorHandler(w)
	return
 }

 var tokenDetails *tools.CoinDetails
 tokenDetails = database.GetUserCoinDetails(params.Username)
 if tokenDetails == nil {
	log.Error(err)
	api.InternalErrorHandler(w)
	return
 }

 var response = api.CoinBalanceResponse{
	Balance: (*tokenDetails).Balance,
	Code: http.StatusOK,
	Coins: (*tokenDetails).Coins,
 }
 w.Header().Set("Content-Type", "application/json")
err =json.NewEncoder(w).Encode(response)
if err != nil {
	log.Error(err)
	api.InternalErrorHandler(w)
	return
 }
}