package conditionallogic

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/cmd/3_control_flow_and_function/internal/logger"
)

type ConditionalLogic interface {
	DayOfTheWeek()
	TypeInspector()
}

type conditionalLogicDependency struct{}

func InitConditionalUseCase() ConditionalLogic {
	return &conditionalLogicDependency{}
}

func (c *conditionalLogicDependency) DayOfTheWeek() {
	fmt.Println("Enter an integer from range of 1 to 7")
	var input int
	var err error
	if _, err = fmt.Scanln(&input); err != nil {
		logger.Log.Errorf("Error occurred while reading input: %v", err)
		panic(err)
	}

	switch {
	case input >= 1 && input < 7:
		logger.Log.Debugf("Day of The %d is %s", input, time.Weekday(input).String())
	case input == 7:
		logger.Log.Debugf("Day of The %d is %s", input, time.Weekday(0).String())
	default:
		logger.Log.Debug("Invalid Day")
	}
}

func (c *conditionalLogicDependency) TypeInspector() {
	fmt.Println("Enter anything and find the type")
	var input string
	var err error
	if _, err = fmt.Scanln(&input); err != nil {
		logger.Log.Errorf("Error occurred while reading input: %v", err)
		panic(err)
	}

	var raw interface{}
	if err = json.Unmarshal([]byte(input), &raw); err == nil {
		switch t := raw.(type) {
		case bool:
			logger.Log.Debug("I'm a bool")
		case float64:
			logger.Log.Debug("I'm a number")
		case string:
			logger.Log.Debug("I'm a string")
		default:
			logger.Log.Debugf("Don't know type %T", t)
		}
	} else {
		logger.Log.Errorf("Couldn't parse: %s", input)
	}
}
