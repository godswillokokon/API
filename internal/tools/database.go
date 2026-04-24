package tools

type LoginDetails struct {
	AuthToken string
	Username string
}
type CoinDetails struct {
	Coins int64
	Balance int64
}
type DatabaseInterface interface {
 GetUserLoginDetails(username string) *LoginDetails
 GetUserCoinDetails(username string) *CoinDetails
 SetupDatabase() error
}

func NewDatabase() (DatabaseInterface, error) {
	var database DatabaseInterface = &mockDB{}
	var err error = database.SetupDatabase()
	if err != nil {
		return nil, err
	}
	return database, nil
	}
