package loop

import (
	"encoding/json"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/3_control_flow_and_function/internal/logger"
	"github.com/spatialcurrent/go-math/pkg/math"
)

type Loop interface {
	FizzBuzz()
	SliceSummation(inputRange []int) int
	ValidateSummation(inputRange []int, actual int)
}

type loop struct{}

func InitLoopUseCase() Loop {
	return &loop{}
}

func (l *loop) FizzBuzz() {
	for i := 1; i <= 100; i++ {
		switch { // switch on true
		case i%3 == 0 && i%5 == 0:
			logger.Log.Debug("FizzBuzz")
		case i%3 == 0:
			logger.Log.Debug("Fizz")
		case i%5 == 0:
			logger.Log.Debug("Buzz")
		default:
			logger.Log.Debug(i)
		}
	}
}

func (l *loop) SliceSummation(inputRange []int) int {
	var sum int
	for _, value := range inputRange {
		sum += value
	}
	return sum
}

func (l *loop) ValidateSummation(inputRange []int, actual int) {
	expected, _ := math.Sum(inputRange)
	assert := struct {
		Input    []int
		Expected interface{}
		Actual   int
	}{
		Input:    inputRange,
		Expected: expected,
		Actual:   actual,
	}

	b, _ := json.Marshal(assert)
	logger.Log.Debug(string(b))
}
