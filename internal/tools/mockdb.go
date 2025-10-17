package tools

import "time"

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	"testuser": {AuthToken: "123456789", Username: "testuser"},
	"alice":    {AuthToken: "alice_token", Username: "alice"},
	"bob":      {AuthToken: "bob_token", Username: "bob"},
}

var mockCoinDetails = map[string]CoinDetails{
	"testuser": {Coins: 1000, Username: "testuser"},
	"alice":    {Coins: 500, Username: "alice"},
	"bob":      {Coins: 750, Username: "bob"},
}

func (db *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	time.Sleep(time.Second * 1)
	var clientData, ok = mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &clientData
}

func (db *mockDB) GetUserCoinDetails(username string) *CoinDetails {
	time.Sleep(time.Second * 1)
	var coinData, ok = mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &coinData
}

func (db *mockDB) SetupDatabase() error {
	return nil
}
