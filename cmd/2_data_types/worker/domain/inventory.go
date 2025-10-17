package domain

import (
	"encoding/json"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/2_data_types/worker/internal/logger"
)

type Item struct {
	Name     string
	Price    float64
	Quantity int
}

type Inventory struct {
	Items map[string]*Item
}

func (i Inventory) AddItem(item Item) {
	existsItem, ok := i.Items[item.Name]
	if ok {
		// Deep copy of existing item
		beforeByte, _ := json.Marshal(existsItem)
		var before Item
		if err := json.Unmarshal(beforeByte, &before); err != nil {
			logger.Log.Errorf("error when marshalling item %s", err)
		}

		existsItem.Price = item.Price
		existsItem.Quantity += item.Quantity

		logger.Log.Info("Updating existing item", i.LogUpdate(before, *i.Items[item.Name]))
	} else {
		i.Items[item.Name] = &item

		marshal, _ := json.MarshalIndent(i.Items[item.Name], "", "  ")
		logger.Log.Info("Adding new item of ", string(marshal))
	}
}

func (i Inventory) PrintInventory() {
	b, _ := json.MarshalIndent(i.Items, "", "  ")
	logger.Log.Infof("Inventory data summary: %s", string(b))
}

func (i Inventory) LogUpdate(before Item, after Item) string {
	type LogUpdate struct {
		Before interface{} `json:"before"`
		After  interface{} `json:"after"`
	}

	type Log struct {
		Name     string
		Price    LogUpdate
		Quantity LogUpdate
	}

	log := Log{
		Name: before.Name,
		Price: LogUpdate{
			Before: before.Price,
			After:  after.Price,
		},
		Quantity: LogUpdate{
			Before: before.Quantity,
			After:  after.Quantity,
		},
	}

	parseJson, _ := json.MarshalIndent(log, "", "  ")
	return string(parseJson)
}
