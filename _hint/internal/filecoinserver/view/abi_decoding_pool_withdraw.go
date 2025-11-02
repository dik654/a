package view

import (
	"encoding/hex"
	"fmt"
	gobig "math/big"
	"strings"

	"github.com/KimDaeikk/fm-go-rpc/pkg/jsonabi"
	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
)

func AbiDecodingPoolWithdraw(ethReturnBytes []byte) (*gobig.Int, *gobig.Int, error) {
	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
	if err != nil {
		return nil, nil, fmt.Errorf("converting abi file to struct error: %v", err)
	}
	selectorBytes, err := hex.DecodeString("7bfe950c")
	if err != nil {
		return nil, nil, fmt.Errorf("decoding function selector error: %v", err)
	}
	method, err := contractABI.MethodById(selectorBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("abi method by id error: %v", err)
	}

	// ABI 디코딩
	decoded, err := contractABI.Unpack(method.Name, ethReturnBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to unpack ABI data: %v", err)
	}

	// 반환된 값의 길이 검사
	if len(decoded) < 2 {
		return nil, nil, fmt.Errorf("unexpected number of return values")
	}

	// 각 반환 값을 저장할 변수들
	var fil, zfil *gobig.Int

	if v, ok := decoded[0].(*gobig.Int); ok {
		fil = v
	} else {
		return nil, nil, fmt.Errorf("unexpected type for zfil")
	}

	if v, ok := decoded[1].(*gobig.Int); ok {
		zfil = v
	} else {
		return nil, nil, fmt.Errorf("unexpected type for hotFil")
	}

	return fil, zfil, nil
}
