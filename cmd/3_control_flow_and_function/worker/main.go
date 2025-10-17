package main

import (
	"fmt"
	"math/rand"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/3_control_flow_and_function/internal/logger"
	conditionallogic "github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/3_control_flow_and_function/worker/conditional_logic"
	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/3_control_flow_and_function/worker/function"
	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/3_control_flow_and_function/worker/loop"
)

func init() {
	logger.InitNewLogger("control-flow-and-function-app")
}

func main() {
	loopUseCase := loop.InitLoopUseCase()

	logger.Log.Info("====== START RUNNING FIZZBUZZ =====")
	loopUseCase.FizzBuzz()
	logger.Log.Info("====== FINISH RUNNING FIZZBUZZ ===== ")
	fmt.Println("\n")

	logger.Log.Info("====== START RUNNING SLICE SUMMATION =====")
	sliceLength := rand.Intn(10) + 3
	var sliceInt []int
	for i := 0; i < sliceLength; i++ {
		sliceInt = append(sliceInt, rand.Intn(20)+1)
	}
	sliceSum := loopUseCase.SliceSummation(sliceInt)
	loopUseCase.ValidateSummation(sliceInt, sliceSum)
	logger.Log.Info("====== FINISH RUNNING SLICE SUMMATION ===== ")
	fmt.Println("\n")

	conditionalLogicUC := conditionallogic.InitConditionalUseCase()

	logger.Log.Info("====== START RUNNING DAY OF THE WEEK =====")
	conditionalLogicUC.DayOfTheWeek()
	logger.Log.Info("====== FINISH RUNNING DAY OF THE WEEK ===== ")
	fmt.Println("\n")

	logger.Log.Info("====== START RUNNING TYPE INSPECTOR =====")
	conditionalLogicUC.TypeInspector()
	logger.Log.Info("====== FINISH RUNNING TYPE INSPECTOR ===== ")
	fmt.Println("\n")

	functionUseCase := function.InitFunctionUseCase()

	logger.Log.Info("====== START RUNNING MULTIPLE RETURN VALUES =====")
	randA := rand.Intn(20) + 10
	randB := rand.Intn(20) + 10
	sum, product := functionUseCase.MultipleReturnValues(randA, randB)
	logger.Log.Debugf("The sum of %d and %d is: %d and the product: %d\n", randA, randB, sum, product)
	logger.Log.Info("====== FINISH RUNNING MULTIPLE RETURN VALUES =====")
	fmt.Println("\n")

	logger.Log.Info("====== START RUNNING SUM ALL =====")
	if value, err := functionUseCase.SumAll(sliceInt...); err != nil {
		fmt.Println(err)
	} else {
		logger.Log.Debugf("The sum of %v is %d\n", sliceInt, value)
	}
	logger.Log.Info("====== FINISH RUNNING SUM ALL =====")
}
