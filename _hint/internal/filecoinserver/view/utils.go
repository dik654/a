package view

import (
	"fmt"
	"strings"
)

func RemoveDotFromNumberString(number string) string {
	return strings.Replace(number, ".", "", -1)
}

func InsertDecimalPoint(valueStr string) string {
	if len(valueStr) <= 18 {
		// 만약 자릿수가 18자리 이하라면, 앞에 0을 추가한 후 소수점을 넣음
		paddedValue := fmt.Sprintf("%018s", valueStr)
		return "0." + paddedValue
	}
	// 마지막 18번째 자리에 소수점을 삽입
	intPart := valueStr[:len(valueStr)-18]
	decimalPart := valueStr[len(valueStr)-18:]
	return intPart + "." + decimalPart
}
