package server

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"twitter-design/internal/api"
	"twitter-design/internal/eventbus"
	"twitter-design/internal/store"
	"twitter-design/internal/util"
)

//
// ===== RUN SERVER =====
//

func Run() {
	mux := http.NewServeMux()

	// ---- Write endpoints ----
	mux.HandleFunc("POST /accounts", createAccount)
	mux.HandleFunc("POST /accounts/topup", topup)
	mux.HandleFunc("POST /orders", createOrder)
	mux.HandleFunc("POST /orders/cancel", cancelOrder)

	// ---- Read endpoints ----
	mux.HandleFunc("GET /accounts/balances", getBalances)
	mux.HandleFunc("GET /accounts/orders", getOrders)
	mux.HandleFunc("GET /accounts/trades", getTrades)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

//
// ===== WRITE HANDLERS =====
//

func createAccount(w http.ResponseWriter, r *http.Request) {
	id := util.GenerateID()

	store.ExecuteAtomic(func(s *store.Store) {
		s.CreateAccount(id)

		eventbus.Publish("accounts.created", api.AccountCreated{
			AccountID: id,
			Timestamp: time.Now(),
		})
	})

	writeJSON(w, map[string]string{"account_id": id})
}

func topup(w http.ResponseWriter, r *http.Request) {
	var cmd api.TopUpBalanceCmd
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	store.ExecuteAtomic(func(s *store.Store) {
		s.Deposit(cmd.AccountID, cmd.Asset, cmd.Amount)

		eventbus.Publish("balances.deposited", api.BalanceDeposited{
			AccountID: cmd.AccountID,
			Asset:     cmd.Asset,
			Amount:    cmd.Amount,
			Timestamp: time.Now(),
		})
	})

	w.WriteHeader(http.StatusAccepted)
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	var cmd api.CreateOrderCmd
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if cmd.Symbol == "USD" {
		http.Error(w, "cannot trade USD as asset", http.StatusBadRequest)
		return
	}

	if cmd.Side != api.SideBuy && cmd.Side != api.SideSell {
		http.Error(w, "invalid side", http.StatusBadRequest)
		return
	}

	orderID := util.GenerateID()

	var ok bool

	store.ExecuteAtomic(func(s *store.Store) {

		asset := cmd.Symbol
		quote := "USD"

		if cmd.Side == api.SideBuy {
			cost := cmd.Price * cmd.Qty
			ok = s.Reserve(cmd.AccountID, quote, cost)
		} else { // SELL
			ok = s.Reserve(cmd.AccountID, asset, cmd.Qty)
		}

		if !ok {
			return
		}

		order := api.Order{
			ID:        orderID,
			AccountID: cmd.AccountID,
			Symbol:    asset,
			Side:      cmd.Side,
			Price:     cmd.Price,
			Qty:       cmd.Qty,
			Status:    api.OrderStatusOpen,
			CreatedAt: time.Now(),
		}

		s.CreateOrder(order)

		eventbus.Publish("orders.created", api.OrderAccepted{
			OrderID:   order.ID,
			AccountID: order.AccountID,
			Symbol:    order.Symbol,
			Side:      order.Side,
			Price:     order.Price,
			Qty:       order.Qty,
			Timestamp: time.Now(),
		})
	})

	if !ok {
		http.Error(w, "insufficient funds", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func cancelOrder(w http.ResponseWriter, r *http.Request) {
	var cmd api.CancelOrderCmd
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	store.ExecuteAtomic(func(s *store.Store) {
		order, ok := s.GetOrder(cmd.OrderID)
		if !ok {
			return
		}

		if order.Status == api.OrderStatusFilled || order.Status == api.OrderStatusCancelled {
			return
		}

		order.Status = api.OrderStatusCancelled
		s.UpdateOrder(order)

		// naive release (USD only)
		remaining := (order.Qty - order.FilledQty) * order.Price
		s.Release(order.AccountID, "USD", remaining)

		eventbus.Publish("orders.cancelled", api.OrderCancelled{
			OrderID:   order.ID,
			Timestamp: time.Now(),
		})
	})

	w.WriteHeader(http.StatusAccepted)
}

//
// ===== READ HANDLERS =====
//

func getBalances(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	store.SelectAtomic(func(s *store.Store) {
		resp := s.GetBalances(accountID)
		writeJSON(w, resp)
	})
}

func getOrders(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	store.SelectAtomic(func(s *store.Store) {
		orders := s.GetOrdersByAccount(accountID)
		writeJSON(w, orders)
	})
}

func getTrades(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	store.SelectAtomic(func(s *store.Store) {
		trades := s.GetTradesByAccount(accountID)
		writeJSON(w, trades)
	})
}

//
// ===== HELPERS =====
//

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
