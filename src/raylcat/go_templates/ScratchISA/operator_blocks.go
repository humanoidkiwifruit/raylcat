package ScratchISA

import (
	"math"
	"math/rand/v2"
	"strings"
	"unicode/utf8"
)

func Operator_add(num1 ScratchValue, num2 ScratchValue) ScratchValue {
	return ValueFromFloat64(num1.NumberValue + num2.NumberValue)
}

func Operator_subtract(num1 ScratchValue, num2 ScratchValue) ScratchValue {
	return ValueFromFloat64(num1.NumberValue - num2.NumberValue)
}

func Operator_multiply(num1 ScratchValue, num2 ScratchValue) ScratchValue {
	return ValueFromFloat64(num1.NumberValue * num2.NumberValue)
}

func Operator_divide(num1 ScratchValue, num2 ScratchValue) ScratchValue {
	return ValueFromFloat64(num1.NumberValue / num2.NumberValue)
}
func Operator_random(from ScratchValue, to ScratchValue) ScratchValue {
	if math.Trunc(from.NumberValue) != from.NumberValue || math.Trunc(to.NumberValue) != to.NumberValue { //from or to has decimal places
		randFloatingPoint := from.NumberValue + rand.Float64()*(to.NumberValue-from.NumberValue)
		return ValueFromFloat64(math.Round(randFloatingPoint*100) / 100)
	} else { //both of the inputs are 'integers'
		return ValueFromFloat64(float64(int(from.NumberValue) + rand.N(int(to.NumberValue-from.NumberValue+1))))
	}
}
func Operator_gt(operand1 ScratchValue, operand2 ScratchValue) bool {
	return operand1.NumberValue > operand2.NumberValue
}

func Operator_lt(operand1 ScratchValue, operand2 ScratchValue) bool {
	return operand1.NumberValue < operand2.NumberValue
}

func Operator_equals(operand1 ScratchValue, operand2 ScratchValue) bool {
	return operand1 == operand2
}

func Operator_and(operand2 bool, operand1 bool) bool {
	return operand2 && operand1
}

func Operator_or(operand1 bool, operand2 bool) bool {
	return operand1 || operand2
}

func Operator_not(operand bool) bool {
	return !operand
}

func Operator_join(string1 ScratchValue, string2 ScratchValue) ScratchValue {
	return ValueFromString(string1.StringValue + string2.StringValue)
}

func Operator_letter_of(letter ScratchValue, inputstring ScratchValue) ScratchValue { //inputstring mustn't be named string as it would conflict
	runes := []rune(inputstring.StringValue)
	index := int(letter.NumberValue) - 1 //scratch starts at 1
	if index < 0 || index >= len(runes) {
		return ValueFromString("")
	}
	char := string(runes[index])
	return ValueFromString(char)
}

func Operator_length(string ScratchValue) ScratchValue {
	return ValueFromFloat64(float64(utf8.RuneCountInString(string.StringValue)))
}

func Operator_contains(string1 ScratchValue, string2 ScratchValue) bool {
	return strings.Contains(string1.StringValue, string2.StringValue)
}

func Operator_mod(num1 ScratchValue, num2 ScratchValue) ScratchValue {
	return ValueFromFloat64(math.Mod(num1.NumberValue, num2.NumberValue))
}
func Operator_round(num ScratchValue) ScratchValue {
	return ValueFromFloat64(math.Round(num.NumberValue))
}

func Operator_mathop(num, operator ScratchValue) ScratchValue {
	input := num.NumberValue
	return_number := 0.0
	switch {
	case operator.StringValue == "abs":
		return_number = math.Abs(input)
	case operator.StringValue == "floor":
		return_number = math.Floor(input)
	case operator.StringValue == "ceiling":
		return_number = math.Ceil(input)
	case operator.StringValue == "sqrt":
		return_number = math.Sqrt(input)
	case operator.StringValue == "sin":
		radians := input * (math.Pi / 180.0)
		return_number = math.Sin(radians)
	case operator.StringValue == "cos":
		radians := input * (math.Pi / 180.0)
		return_number = math.Cos(radians)
	case operator.StringValue == "tan":
		radians := input * (math.Pi / 180.0)
		return_number = math.Tan(radians)
	case operator.StringValue == "asin":
		radians := input * (math.Pi / 180.0)
		return_number = math.Asin(radians)
	case operator.StringValue == "acos":
		radians := input * (math.Pi / 180.0)
		return_number = math.Acos(radians)
	case operator.StringValue == "atan":
		radians := input * (math.Pi / 180.0)
		return_number = math.Atan(radians)
	case operator.StringValue == "ln":
		return_number = math.Log(input)
	}
	return ValueFromFloat64(return_number)
}
