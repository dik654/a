package view

import (
	"encoding/hex"
	"fmt"
	gobig "math/big"
	"strings"

	"github.com/KimDaeikk/fm-go-rpc/pkg/jsonabi"
	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
)

func AbiDecodingPoolBorrow(returnBytes []byte) (*gobig.Int, *gobig.Int, error) {
	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
	if err != nil {
		return nil, nil, fmt.Errorf("converting abi file to struct error: %v", err)
	}
	selectorBytes, err := hex.DecodeString("fbf37739")
	if err != nil {
		return nil, nil, fmt.Errorf("decoding function selector error: %v", err)
	}
	method, err := contractABI.MethodById(selectorBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("abi method by id error: %v", err)
	}

	// ABI 디코딩
	decoded, err := contractABI.Unpack(method.Name, returnBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to unpack ABI data: %v", err)
	}

	if len(decoded) < 2 {
		return nil, nil, fmt.Errorf("unexpected number of return values")
	}

	var fil, bufferFil *gobig.Int

	// 반환된 값의 타입 검사 및 변환
	if v, ok := decoded[0].(*gobig.Int); ok {
		fil = v
	} else {
		return nil, nil, fmt.Errorf("unexpected type for fil")
	}
	if v, ok := decoded[1].(*gobig.Int); ok {
		bufferFil = v
	} else {
		return nil, nil, fmt.Errorf("unexpected type for fil")
	}

	return fil, bufferFil, nil
}
