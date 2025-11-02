package view

import (
	"bytes"
	"fmt"

	cbg "github.com/whyrusleeping/cbor-gen"
)

func LotusDecodingCbor(returnBytes []byte) ([]byte, error) {
	// CBOR 디코딩을 위한 버퍼 생성
	buf := bytes.NewReader(returnBytes)

	// CBOR 디코딩 수행, 최대 길이 1MB (1024*1024 바이트)로 설정
	decodedData, err := cbg.ReadByteArray(buf, 1024*1024)
	if err != nil {
		return nil, fmt.Errorf("failed to decode CBOR data: %v", err)
	}
	return decodedData, nil
}
