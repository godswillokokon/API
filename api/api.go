package api

// Coint Balance Params
type CoinBalanceParams struct { 
  Username string
}

// Coin Balance Response
type CoinBalanceResponse struct { 
    // Success Code
	Code int

	// Account Balance
	Balance int64
}
type Error struct {
	Code int
	Message string
}

func WriteError(w http.ResponseWriter, message string code int) {
	resp := Error{
		Code: code,
		Message: message,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(resp)
} 

var (
	RequestErrorHandler = func(w http.ResponseWriter, err error) {
		WriteError(w, err.Error(), http.StatusBadRequest)
	}
	InternalErrorHandler = func(w http.ResponseWriter) {
		WriteError(w, "Internal Server Error", http.StatusInternalServerError)
	}
)