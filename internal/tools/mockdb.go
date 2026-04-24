package tools

import (
	"time"
)
type mockDB struct {}

var mockLoginDetails = map[string]LoginDetails{
	"alex": {
		AuthToken: "123ABC",
		Username: "alex",
	},
	"bob": {
		AuthToken: "456DEF",
		Username: "bob",
	},
	"charlie": {
		AuthToken: "789GHI",
		Username: "charlie",
	},
}
var mockCoinDetails = map[string]CoinDetails{
	"alex": {
		Coins: 100,
		Balance: 200,
	},
	"bob": {
		Coins: 200,
		Balance: 800,
	},
	"charlie": {
		Coins: 300,
		Balance: 700,
	},
}

func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
//  Sim DB call
time.Sleep(time.Second * 1)

var clientData = LoginDetails{}
clientData, ok := mockLoginDetails[username]
if !ok {
	return nil
}
return &clientData
}

func (d *mockDB) GetUserCoinDetails(username string) *CoinDetails {
//  Sim DB call
time.Sleep(time.Second * 1)

var clientData = CoinDetails{}
clientData, ok := mockCoinDetails[username]
if !ok {
	return nil
}
return &clientData
}
func (d *mockDB) SetupDatabase() error {
	return nil
}