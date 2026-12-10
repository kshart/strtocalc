package parser

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

type ValueOp struct {
	value float64
	op    string
}

func Run(str string) (string, error) {
	workStr := str

	for {
		from := strings.LastIndex(workStr, "(")
		if from < 0 {
			break
		}

		substr := workStr[from+1:]
		to := strings.Index(substr, ")")
		substr = workStr[from+1 : from+1+to]

		value, err := runSimpleExpression(substr)

		if err != nil {
			return "", err
		}

		workStr = workStr[:from] + value + workStr[from+1+to+1:]
	}

	return runSimpleExpression(workStr)
}

func runSimpleExpression(str string) (string, error) {
	valueOpArr := []ValueOp{}
	workStr := str
	for {
		index := strings.IndexAny(workStr, "^/*+-")

		if index < 0 {
			value, err := strconv.ParseFloat(workStr, 64)
			valueOpArr = append(valueOpArr, ValueOp{value, ""})

			if err != nil {
				return "", err
			}

			break
		}

		value, err := strconv.ParseFloat(workStr[:index], 64)
		if err != nil {
			return "", err
		}

		valueOpArr = append(valueOpArr, ValueOp{value, workStr[index : index+1]})
		workStr = workStr[index+1:]
	}

	for {
		if len(valueOpArr) <= 1 {
			break
		}

		for i, valueOp := range valueOpArr {
			if valueOp.op == "^" {
				valueOpArr[i].op = "?"
				valueOpArr[i+1].value = math.Pow(valueOp.value, valueOpArr[i+1].value)
			}
		}

		valueOpArr = slices.DeleteFunc(valueOpArr, func(valueOp ValueOp) bool {
			return valueOp.op == "?"
		})

		for i, valueOp := range valueOpArr {
			switch valueOp.op {
			case "/":
				valueOpArr[i].op = "?"
				valueOpArr[i+1].value = valueOp.value / valueOpArr[i+1].value
			case "*":
				valueOpArr[i].op = "?"
				valueOpArr[i+1].value = valueOp.value * valueOpArr[i+1].value
			}
		}

		valueOpArr = slices.DeleteFunc(valueOpArr, func(valueOp ValueOp) bool {
			return valueOp.op == "?"
		})

		for i, valueOp := range valueOpArr {
			switch valueOp.op {
			case "+":
				valueOpArr[i].op = "?"
				valueOpArr[i+1].value = valueOp.value + valueOpArr[i+1].value
			case "-":
				valueOpArr[i].op = "?"
				valueOpArr[i+1].value = valueOp.value - valueOpArr[i+1].value
			}
		}

		valueOpArr = slices.DeleteFunc(valueOpArr, func(valueOp ValueOp) bool {
			return valueOp.op == "?"
		})
	}

	return strconv.FormatFloat(valueOpArr[0].value, 'f', -1, 64), nil
}
