package engine

import (
	"log"
	"time"

	"twitter-design/internal/api"
	"twitter-design/internal/eventbus"
	"twitter-design/internal/util"
)

var books = make(map[string]*OrderBook)

// orderID → order (for fast cancel)
var orderIndex = make(map[string]*api.Order)

type OrderBook struct {
	Bids []*api.Order // highest price first
	Asks []*api.Order // lowest price first
}

func Run() {
	handler := eventbus.Subscribe(
		"orders.created",
		"orders.cancelled",
	)

	for {
		topic, event := handler.Next()

		switch topic {
		case "orders.created":
			handleOrderCreated(event)

		case "orders.cancelled":
			handleOrderCancelled(event)

		default:
			log.Printf("engine: unknown topic %s\n", topic)
		}
	}
}

func handleOrderCreated(event api.Event) {
	e, ok := event.(api.OrderAccepted)
	if !ok {
		log.Println("engine: invalid OrderAccepted")
		return
	}

	book := getOrCreateBook(e.Symbol)

	order := &api.Order{
		ID:        e.OrderID,
		AccountID: e.AccountID,
		Symbol:    e.Symbol,
		Side:      e.Side,
		Price:     e.Price,
		Qty:       e.Qty,
		FilledQty: 0,
		Status:    api.OrderStatusOpen,
		CreatedAt: time.Now(),
	}

	orderIndex[order.ID] = order

	matchOrder(book, order)

	// If still has remaining qty → insert to book
	if remaining(order) > 0 && order.Status != api.OrderStatusCancelled {
		insertOrder(book, order)
	} else {
		delete(orderIndex, order.ID)
	}
}

func handleOrderCancelled(event api.Event) {
	e, ok := event.(api.OrderCancelled)
	if !ok {
		log.Println("engine: invalid OrderCancelled")
		return
	}

	order, ok := orderIndex[e.OrderID]
	if !ok {
		return // already filled or not found
	}

	book := books[order.Symbol]

	removeOrder(book, order.ID)

	order.Status = api.OrderStatusCancelled
	delete(orderIndex, order.ID)
}

func matchOrder(book *OrderBook, incoming *api.Order) {
	if incoming.Side == api.SideBuy {
		matchBuy(book, incoming)
	} else {
		matchSell(book, incoming)
	}
}

func matchBuy(book *OrderBook, buy *api.Order) {
	for len(book.Asks) > 0 && remaining(buy) > 0 {
		bestAsk := book.Asks[0]

		if bestAsk.Price > buy.Price {
			break // no match
		}

		executeTrade(buy, bestAsk)

		if remaining(bestAsk) == 0 {
			book.Asks = book.Asks[1:]
			delete(orderIndex, bestAsk.ID)
		}
	}
}

func matchSell(book *OrderBook, sell *api.Order) {
	for len(book.Bids) > 0 && remaining(sell) > 0 {
		bestBid := book.Bids[0]

		if bestBid.Price < sell.Price {
			break // no match
		}

		executeTrade(bestBid, sell)

		if remaining(bestBid) == 0 {
			book.Bids = book.Bids[1:]
			delete(orderIndex, bestBid.ID)
		}
	}
}

func executeTrade(buy, sell *api.Order) {
	qty := min(remaining(buy), remaining(sell))

	buy.FilledQty += qty
	sell.FilledQty += qty

	price := sell.Price // simple rule

	eventbus.Publish("trades.executed", api.TradeExecuted{
		TradeID:     util.GenerateID(),
		BuyOrderID:  buy.ID,
		SellOrderID: sell.ID,
		Symbol:      buy.Symbol,
		Price:       price,
		Qty:         qty,
		Timestamp:   time.Now(),
	})

	updateStatus(buy)
	updateStatus(sell)
}

func getOrCreateBook(symbol string) *OrderBook {
	book, ok := books[symbol]
	if !ok {
		book = &OrderBook{
			Bids: []*api.Order{},
			Asks: []*api.Order{},
		}
		books[symbol] = book
	}
	return book
}

func insertOrder(book *OrderBook, order *api.Order) {
	if order.Side == api.SideBuy {
		insertBid(book, order)
	} else {
		insertAsk(book, order)
	}
}

func insertBid(book *OrderBook, order *api.Order) {
	i := 0
	for i < len(book.Bids) && book.Bids[i].Price >= order.Price {
		i++
	}

	book.Bids = append(book.Bids, nil)
	copy(book.Bids[i+1:], book.Bids[i:])
	book.Bids[i] = order
}

func insertAsk(book *OrderBook, order *api.Order) {
	i := 0
	for i < len(book.Asks) && book.Asks[i].Price <= order.Price {
		i++
	}

	book.Asks = append(book.Asks, nil)
	copy(book.Asks[i+1:], book.Asks[i:])
	book.Asks[i] = order
}

func removeOrder(book *OrderBook, orderID string) {
	for i, o := range book.Bids {
		if o.ID == orderID {
			book.Bids = append(book.Bids[:i], book.Bids[i+1:]...)
			return
		}
	}

	for i, o := range book.Asks {
		if o.ID == orderID {
			book.Asks = append(book.Asks[:i], book.Asks[i+1:]...)
			return
		}
	}
}

func remaining(o *api.Order) float64 {
	return o.Qty - o.FilledQty
}

func updateStatus(o *api.Order) {
	if o.FilledQty == 0 {
		o.Status = api.OrderStatusOpen
	} else if o.FilledQty < o.Qty {
		o.Status = api.OrderStatusPartial
	} else {
		o.Status = api.OrderStatusFilled
	}
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
