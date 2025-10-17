package main

import (
	"math/rand"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/4_concurrency_error_handling/internal/logger"
	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/4_concurrency_error_handling/worker/usecase"
)

func init() {
	logger.InitNewLogger("concurrency-error-handling-app")
}

func main() {
	sliceLength := rand.Intn(20) + 10
	randomIds := make([]int, sliceLength)
	for i := 0; i < sliceLength; i++ {
		randomIds[i] = rand.Intn(250) + 1
	}
	productUseCase := usecase.NewProductUseCase(randomIds...)
	if err := productUseCase.RunProductDataAggregator(); err != nil {
		panic(err)
	}
}
