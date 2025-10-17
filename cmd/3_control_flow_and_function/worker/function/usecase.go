package function

import "github.com/spatialcurrent/go-math/pkg/math"

type FunctionUseCase interface {
	MultipleReturnValues(a, b int) (sum int, product int)
	SumAll(...int) (interface{}, error)
}

type functionUseCase struct{}

func InitFunctionUseCase() FunctionUseCase {
	return &functionUseCase{}
}

func (f *functionUseCase) MultipleReturnValues(a, b int) (sum int, product int) {
	sum = a + b
	product = a * b

	return
}

func (f *functionUseCase) SumAll(nums ...int) (interface{}, error) {
	return math.Sum(nums)
}
