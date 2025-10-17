package main

import (
	"math/rand"
	"time"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/2_data_types/worker/domain"
	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/2_data_types/worker/internal/logger"
)

func init() {
	logger.InitNewLogger("inventory-app")
}

func main() {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	randomItemName := []string{
		"Apple", "Banana", "Orange",
	}

	var inventory domain.Inventory
	inventory.Items = make(map[string]*domain.Item)
	for i := 0; i < 5; i++ {
		item := domain.Item{
			Name:     randomItemName[rand.Intn(len(randomItemName))],
			Price:    float64(r.Intn(15000) + 6000),
			Quantity: rand.Intn(10) + 1,
		}

		inventory.AddItem(item)
	}

	inventory.PrintInventory()
}
