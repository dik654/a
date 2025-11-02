package view

import (
	"encoding/hex"
	"fmt"
	gobig "math/big"
	"strings"

	"github.com/KimDaeikk/fm-go-rpc/pkg/jsonabi"
	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
)

func AbiDecodingPoolDeposit(ethReturnBytes []byte) (*gobig.Int, *gobig.Int, *gobig.Int, *gobig.Int, error) {
	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("converting abi file to struct error: %v", err)
	}
	selectorBytes, err := hex.DecodeString("d0e30db0")
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("decoding function selector error: %v", err)
	}
	method, err := contractABI.MethodById(selectorBytes)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("abi method by id error: %v", err)
	}
	// ABI 디코딩
	decoded, err := contractABI.Unpack(method.Name, ethReturnBytes)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("failed to unpack ABI data: %v", err)
	}

	// 반환된 값의 길이 검사
	if len(decoded) < 4 {
		return nil, nil, nil, nil, fmt.Errorf("unexpected number of return values")
	}

	// 각 반환 값을 저장할 변수들
	var fil, zfil, hotFil, coldFil *gobig.Int

	// 반환된 값의 타입 검사 및 변환
	if v, ok := decoded[0].(*gobig.Int); ok {
		fil = v
	} else {
		return nil, nil, nil, nil, fmt.Errorf("unexpected type for fil")
	}

	if v, ok := decoded[1].(*gobig.Int); ok {
		zfil = v
	} else {
		return nil, nil, nil, nil, fmt.Errorf("unexpected type for zfil")
	}

	if v, ok := decoded[2].(*gobig.Int); ok {
		hotFil = v
	} else {
		return nil, nil, nil, nil, fmt.Errorf("unexpected type for hotFil")
	}

	if v, ok := decoded[3].(*gobig.Int); ok {
		coldFil = v
	} else {
		return nil, nil, nil, nil, fmt.Errorf("unexpected type for coldFil")
	}

	return fil, zfil, hotFil, coldFil, nil
}
