package usecase

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/4_concurrency_error_handling/internal/logger"
	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/4_concurrency_error_handling/worker/domain"
)

type ProductUseCase interface {
	RunProductDataAggregator() error
}

type productUseCase struct {
	ids []int
}

func NewProductUseCase(ids ...int) ProductUseCase {
	return &productUseCase{
		ids: ids,
	}
}

func (p *productUseCase) RunProductDataAggregator() error {
	numRoutines := len(p.ids)
	var wg sync.WaitGroup

	results := make(chan domain.Product, numRoutines)
	errors := make(chan error, numRoutines)

	for _, id := range p.ids {
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()
			logger.Log.Infof("Worker for id #%d start", workerId)
			fetchProduct(id, results, errors)
		}(id)
	}

	wg.Wait()

	close(results)
	close(errors)

	var productTitle []string
	for result := range results {
		productTitle = append(productTitle, result.Title)
	}
	product, _ := json.MarshalIndent(productTitle, "", "  ")
	logger.Log.Infof("Products title: %v", string(product))

	var errorList []error
	for err := range errors {
		errorList = append(errorList, err)
	}
	errorStrings := make([]string, len(errorList))
	for i, err := range errorList {
		errorStrings[i] = err.Error()
	}
	errorMarshall, _ := json.MarshalIndent(errorStrings, "", "  ")
	logger.Log.Errorf("Error Log: %v", string(errorMarshall))

	return nil
}

func fetchProduct(id int, results chan<- domain.Product, errors chan<- error) {
	res, err := http.Get("https://dummyjson.com/products/" + strconv.Itoa(id))
	if err != nil {
		errors <- err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		errors <- fmt.Errorf("id %d returned status %s", id, res.Status)
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		errors <- fmt.Errorf("id %d read error: %w", id, err)
		return
	}

	var product domain.Product
	err = json.Unmarshal(body, &product)
	if err != nil {
		errors <- fmt.Errorf("id %d unmarshal error: %w", id, err)
		return
	}
	results <- product
}
