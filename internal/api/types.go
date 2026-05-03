package api

import "time"

//
// ===== ENUMS =====
//

type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

type OrderStatus string

const (
	OrderStatusOpen      OrderStatus = "open"
	OrderStatusPartial   OrderStatus = "partial"
	OrderStatusFilled    OrderStatus = "filled"
	OrderStatusCancelled OrderStatus = "cancelled"
)

//
// ===== CORE ENTITIES (DB TRUTH) =====
//

type Account struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type Balance struct {
	AccountID string  `json:"account_id"`
	Asset     string  `json:"asset"`
	Available float64 `json:"available"`
	Reserved  float64 `json:"reserved"`
}

type Order struct {
	ID        string      `json:"id"`
	AccountID string      `json:"account_id"`
	Symbol    string      `json:"symbol"`
	Side      Side        `json:"side"`
	Price     float64     `json:"price"`
	Qty       float64     `json:"qty"`
	FilledQty float64     `json:"filled_qty"`
	Status    OrderStatus `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
}

type Trade struct {
	ID          string    `json:"id"`
	BuyOrderID  string    `json:"buy_order_id"`
	SellOrderID string    `json:"sell_order_id"`
	Symbol      string    `json:"symbol"`
	Price       float64   `json:"price"`
	Qty         float64   `json:"qty"`
	Timestamp   time.Time `json:"timestamp"`
}

//
// ===== COMMANDS (WRITE SIDE INPUT) =====
//

type CreateAccountCmd struct{}

type TopUpBalanceCmd struct {
	AccountID string  `json:"account_id"`
	Asset     string  `json:"asset"`
	Amount    float64 `json:"amount"`
}

type CreateOrderCmd struct {
	AccountID string  `json:"account_id"`
	Symbol    string  `json:"symbol"`
	Side      Side    `json:"side"`
	Price     float64 `json:"price"`
	Qty       float64 `json:"qty"`
}

type CancelOrderCmd struct {
	OrderID string `json:"order_id"`
}

//
// ===== EVENTS (SYSTEM OUTPUT / INTERNAL COMMUNICATION) =====
//

type Event interface {
	EventType() string
}

//
// Account / Balance Events
//

type AccountCreated struct {
	AccountID string    `json:"account_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e AccountCreated) EventType() string { return "AccountCreated" }

type BalanceDeposited struct {
	AccountID string    `json:"account_id"`
	Asset     string    `json:"asset"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

func (e BalanceDeposited) EventType() string { return "BalanceDeposited" }

type BalanceReserved struct {
	AccountID string    `json:"account_id"`
	Asset     string    `json:"asset"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

func (e BalanceReserved) EventType() string { return "BalanceReserved" }

type BalanceReleased struct {
	AccountID string    `json:"account_id"`
	Asset     string    `json:"asset"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

func (e BalanceReleased) EventType() string { return "BalanceReleased" }

//
// Order Events
//

type OrderAccepted struct {
	OrderID   string    `json:"order_id"`
	AccountID string    `json:"account_id"`
	Symbol    string    `json:"symbol"`
	Side      Side      `json:"side"`
	Price     float64   `json:"price"`
	Qty       float64   `json:"qty"`
	Timestamp time.Time `json:"timestamp"`
}

func (e OrderAccepted) EventType() string { return "OrderAccepted" }

type OrderCancelled struct {
	OrderID   string    `json:"order_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e OrderCancelled) EventType() string { return "OrderCancelled" }

type OrderPartiallyFilled struct {
	OrderID   string    `json:"order_id"`
	FilledQty float64   `json:"filled_qty"`
	Remaining float64   `json:"remaining_qty"`
	Timestamp time.Time `json:"timestamp"`
}

func (e OrderPartiallyFilled) EventType() string {
	return "OrderPartiallyFilled"
}

type OrderFullyFilled struct {
	OrderID   string    `json:"order_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e OrderFullyFilled) EventType() string { return "OrderFullyFilled" }

//
// Trade Events (FROM ENGINE)
//

type TradeExecuted struct {
	TradeID     string    `json:"trade_id"`
	BuyOrderID  string    `json:"buy_order_id"`
	SellOrderID string    `json:"sell_order_id"`
	Symbol      string    `json:"symbol"`
	Price       float64   `json:"price"`
	Qty         float64   `json:"qty"`
	Timestamp   time.Time `json:"timestamp"`
}

func (e TradeExecuted) EventType() string { return "TradeExecuted" }

//
// ===== READ MODELS (QUERY SIDE) =====
//

type BalanceView struct {
	Asset     string  `json:"asset"`
	Available float64 `json:"available"`
	Reserved  float64 `json:"reserved"`
}

type AccountBalancesResponse struct {
	AccountID string        `json:"account_id"`
	Balances  []BalanceView `json:"balances"`
}

type OrderView struct {
	ID        string      `json:"id"`
	Symbol    string      `json:"symbol"`
	Side      Side        `json:"side"`
	Price     float64     `json:"price"`
	Qty       float64     `json:"qty"`
	FilledQty float64     `json:"filled_qty"`
	Status    OrderStatus `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
}

type TradeView struct {
	ID        string    `json:"id"`
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Qty       float64   `json:"qty"`
	Timestamp time.Time `json:"timestamp"`
}
