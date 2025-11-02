package view

import (
	"fmt"
	"math/big"
	"strings"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/pkg/jsonabi"

	"fm-go-rpc/types"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

func GetTxIndexFromSubmitEvent(receipt *ethtypes.Receipt) (*big.Int, error) {
	var txIndex *big.Int

	parsedABI, err := abi.JSON(strings.NewReader(string(jsonabi.TokenMultisigABI)))
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to parse abi: %v", err))
	}
	for _, vLog := range receipt.Logs {
		// 로그의 주소가 대상 컨트랙트 주소와 일치하는지 확인
		if vLog.Address == common.HexToAddress(types.ETH_HOT_MSIG_ADDRESS) {
			// 이벤트 서명으로 이벤트 정의를 찾습니다 (Topics[0]는 이벤트 해시).
			event, err := parsedABI.EventByID(vLog.Topics[0])
			if err != nil {
				// 해당 ABI에 없는 이벤트는 무시
				continue
			}

			// SubmitTransaction 이벤트인지 확인
			if event.Name == "SubmitTransaction" {
				// SubmitTransaction 이벤트는 txIndex를 Topics[2]에 indexed로 저장합니다.
				// (Topics[0]: 이벤트 해시, Topics[1]: submitter, Topics[2]: txIndex)
				if len(vLog.Topics) < 3 {
					return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("SubmitTransaction event has insufficient topics for txIndex"))
				}
				txIndex = vLog.Topics[2].Big() // big.Int로 직접 가져옴
				return txIndex, nil
			}
		}
	}

	return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("SubmitTransaction event not found in transaction receipt"))
}
