package view

import (
	"encoding/hex"
	"fmt"
	gobig "math/big"
	"strings"

	"github.com/KimDaeikk/fm-go-rpc/pkg/jsonabi"
	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
)

func AbiDecodingPoolPayInterest(ethReturnBytes []byte) (*gobig.Int, error) {
	contractABI, err := ethabi.JSON(strings.NewReader(string(jsonabi.FilmountainABI)))
	if err != nil {
		return nil, fmt.Errorf("converting abi file to struct error: %v", err)
	}
	selectorBytes, err := hex.DecodeString("a15a211c")
	if err != nil {
		return nil, fmt.Errorf("decoding function selector error: %v", err)
	}
	method, err := contractABI.MethodById(selectorBytes)
	if err != nil {
		return nil, fmt.Errorf("abi method by id error: %v", err)
	}

	// ABI 디코딩
	decoded, err := contractABI.Unpack(method.Name, ethReturnBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to unpack ABI data: %v", err)
	}

	// 반환된 값의 길이 검사
	if len(decoded) < 1 {
		return nil, fmt.Errorf("unexpected number of return values")
	}

	// 각 반환 값을 저장할 변수들
	var fil *gobig.Int

	if v, ok := decoded[0].(*gobig.Int); ok {
		fil = v
	} else {
		return nil, fmt.Errorf("unexpected type for zfil")
	}

	return fil, nil
}
