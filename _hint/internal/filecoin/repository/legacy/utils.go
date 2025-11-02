package repository

// import (
// 	"fmt"
// 	"math/big"
// )

// // calculateNewValue는 현재 값과 변경 값을 계산하여 소수점 18자리까지 정확한 결과를 반환합니다.
// func calculateNewValue(currentValue *string, change string) (string, error) {
// 	// 현재 값을 big.Float로 변환
// 	current := new(big.Float)
// 	if currentValue != nil && *currentValue != "" {
// 		if _, ok := current.SetString(*currentValue); !ok {
// 			return "", fmt.Errorf("invalid current value: %v", *currentValue)
// 		}
// 	}

// 	// 변경 값도 big.Float로 변환
// 	changeValue := new(big.Float)
// 	if _, ok := changeValue.SetString(change); !ok {
// 		return "", fmt.Errorf("invalid change value: %v", change)
// 	}

// 	// 현재 값에 변경 값을 더하거나 뺌
// 	newValue := new(big.Float).Add(current, changeValue)

// 	// 소수점 18자리까지 문자열로 변환하여 반환
// 	return newValue.Text('f', 18), nil
// }
