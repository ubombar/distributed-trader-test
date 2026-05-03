package settlement

import (
	"log"

	"twitter-design/internal/api"
	"twitter-design/internal/eventbus"
	"twitter-design/internal/store"
)

func Run() {
	handler := eventbus.Subscribe("trades.executed")

	for {
		_, event := handler.Next()

		switch e := event.(type) {

		case api.TradeExecuted:
			applyTrade(e)

		default:
			log.Printf("settlement: unknown event %T\n", e)
		}
	}
}

func applyTrade(e api.TradeExecuted) {
	store.ExecuteAtomic(func(s *store.Store) {

		// ---- Load orders ----

		buyOrder, ok1 := s.GetOrder(e.BuyOrderID)
		sellOrder, ok2 := s.GetOrder(e.SellOrderID)

		if !ok1 || !ok2 {
			log.Println("settlement: missing orders")
			return
		}

		// ---- Update order fill state ----

		buyOrder.FilledQty += e.Qty
		sellOrder.FilledQty += e.Qty

		updateStatus(&buyOrder)
		updateStatus(&sellOrder)

		s.UpdateOrder(buyOrder)
		s.UpdateOrder(sellOrder)

		// ---- Resolve assets ----
		// Example: BTCUSD → base=BTC, quote=USD

		base, quote := e.Symbol, "USD"

		total := e.Price * e.Qty

		// =========================================================
		// BUY SIDE
		// =========================================================

		// Buyer receives base asset (e.g. BTC)
		s.Deposit(buyOrder.AccountID, base, e.Qty)

		// Buyer spends quote asset (e.g. USD)
		consumeReserved(s, buyOrder.AccountID, quote, total)

		// =========================================================
		// SELL SIDE
		// =========================================================

		// Seller receives quote asset (USD)
		s.Deposit(sellOrder.AccountID, quote, total)

		// Seller spends base asset (BTC)
		consumeReserved(s, sellOrder.AccountID, base, e.Qty)

		// ---- Persist trade ----

		s.CreateTrade(api.Trade{
			ID:          e.TradeID,
			BuyOrderID:  e.BuyOrderID,
			SellOrderID: e.SellOrderID,
			Symbol:      e.Symbol,
			Price:       e.Price,
			Qty:         e.Qty,
			Timestamp:   e.Timestamp,
		})
	})
}

func updateStatus(o *api.Order) {
	switch {
	case o.FilledQty == 0:
		o.Status = api.OrderStatusOpen
	case o.FilledQty < o.Qty:
		o.Status = api.OrderStatusPartial
	default:
		o.Status = api.OrderStatusFilled
	}
}

// consumeReserved removes funds from reserved balance (final spend)
func consumeReserved(s *store.Store, accountID, asset string, amount float64) {
	balances := s.GetBalances(accountID)

	for _, b := range balances {
		if b.Asset != asset {
			continue
		}

		toConsume := amount
		if b.Reserved < toConsume {
			toConsume = b.Reserved
		}

		if toConsume <= 0 {
			return
		}

		// move reserved → spent (by releasing and then deducting)
		s.Release(accountID, asset, toConsume)

		// now remove from available so it’s actually spent
		// (since Release moves reserved → available)
		s.DeductAvailable(accountID, asset, toConsume)

		return
	}
}
