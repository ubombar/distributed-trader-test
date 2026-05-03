package ticker

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"

	"twitter-design/internal/api"
	"twitter-design/internal/eventbus"
)

var (
	mu    sync.Mutex
	files = make(map[string]*os.File)
)

func Run() {
	handler := eventbus.Subscribe("trades.executed")

	log.Println("ticker started")

	for {
		_, event := handler.Next()

		switch e := event.(type) {

		case api.TradeExecuted:
			writeTrade(e)

		default:
			// ignore
		}
	}
}

func writeTrade(t api.TradeExecuted) {
	f := getFile(t.Symbol)

	// JSON line
	b, err := json.Marshal(t)
	if err != nil {
		log.Println("ticker: marshal error:", err)
		return
	}

	_, err = f.Write(append(b, '\n'))
	if err != nil {
		log.Println("ticker: write error:", err)
	}
}

func getFile(symbol string) *os.File {
	mu.Lock()
	defer mu.Unlock()

	// already open
	if f, ok := files[symbol]; ok {
		return f
	}

	// ensure directory exists
	dir := "./data"
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal("ticker: mkdir:", err)
	}

	path := filepath.Join(dir, symbol+".jsonl")

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal("ticker: open file:", err)
	}

	files[symbol] = f
	return f
}
