package store

import (
	"sync"
	"time"

	"twitter-design/internal/api"
)

type Store struct {
	accounts map[string]api.Account
	balances map[string]map[string]api.Balance
	orders   map[string]api.Order
	trades   map[string]api.Trade
}

var (
	mu sync.RWMutex

	s = &Store{
		accounts: make(map[string]api.Account),
		balances: make(map[string]map[string]api.Balance),
		orders:   make(map[string]api.Order),
		trades:   make(map[string]api.Trade),
	}
)

// ExecuteAtomic executes a write transaction
func ExecuteAtomic(fn func(s *Store)) {
	mu.Lock()
	defer mu.Unlock()
	fn(s)
}

// SelectAtomic executes a read transaction
func SelectAtomic(fn func(s *Store)) {
	mu.RLock()
	defer mu.RUnlock()
	fn(s)
}

func (s *Store) GetBalances(accountID string) []api.Balance {
	var out []api.Balance

	accBalances, ok := s.balances[accountID]
	if !ok {
		return out
	}

	for _, b := range accBalances {
		out = append(out, b)
	}
	return out
}

func (s *Store) GetOrder(orderID string) (api.Order, bool) {
	o, ok := s.orders[orderID]
	return o, ok
}

func (s *Store) GetOrdersByAccount(accountID string) []api.Order {
	var out []api.Order
	for _, o := range s.orders {
		if o.AccountID == accountID {
			out = append(out, o)
		}
	}
	return out
}

func (s *Store) GetTradesByAccount(accountID string) []api.Trade {
	var out []api.Trade

	for _, t := range s.trades {
		o1, ok1 := s.orders[t.BuyOrderID]
		o2, ok2 := s.orders[t.SellOrderID]

		if (ok1 && o1.AccountID == accountID) ||
			(ok2 && o2.AccountID == accountID) {
			out = append(out, t)
		}
	}

	return out
}

func (s *Store) CreateAccount(id string) api.Account {
	acc := api.Account{
		ID:        id,
		CreatedAt: time.Now(),
	}

	s.accounts[id] = acc
	s.balances[id] = make(map[string]api.Balance)

	return acc
}

func (s *Store) Deposit(accountID, asset string, amount float64) api.Balance {
	if _, ok := s.balances[accountID]; !ok {
		s.balances[accountID] = make(map[string]api.Balance)
	}

	b := s.balances[accountID][asset]
	b.AccountID = accountID
	b.Asset = asset
	b.Available += amount

	s.balances[accountID][asset] = b
	return b
}

func (s *Store) Reserve(accountID, asset string, amount float64) bool {
	accBalances, ok := s.balances[accountID]
	if !ok {
		return false
	}

	b, ok := accBalances[asset]
	if !ok {
		return false
	}

	if b.Available < amount {
		return false
	}

	b.Available -= amount
	b.Reserved += amount

	accBalances[asset] = b
	return true
}

func (s *Store) Release(accountID, asset string, amount float64) {
	accBalances, ok := s.balances[accountID]
	if !ok {
		return
	}

	b, ok := accBalances[asset]
	if !ok {
		return
	}

	if b.Reserved < amount {
		amount = b.Reserved // guard against negative
	}

	b.Reserved -= amount
	b.Available += amount

	accBalances[asset] = b
}

func (s *Store) CreateOrder(o api.Order) api.Order {
	s.orders[o.ID] = o
	return o
}

func (s *Store) UpdateOrder(o api.Order) {
	s.orders[o.ID] = o
}

func (s *Store) CreateTrade(t api.Trade) {
	s.trades[t.ID] = t
}

func (s *Store) DeductAvailable(accountID, asset string, amount float64) {
	accBalances, ok := s.balances[accountID]
	if !ok {
		return
	}

	b, ok := accBalances[asset]
	if !ok {
		return
	}

	if b.Available < amount {
		amount = b.Available
	}

	b.Available -= amount
	accBalances[asset] = b
}
