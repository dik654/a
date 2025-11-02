package handler

import (
	"context"
	"encoding/json"
	"fm-go-rpc/internal/errs"
	queue_repository "fm-go-rpc/internal/queue/repository"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) GetFailedTasks(ctx context.Context, req *cvpb.GetFailedTasksRequest) (*cvpb.GetFailedTasksResponse, error) {
	records, err := queue_repository.GetFailedTasks(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	var result []*cvpb.SyncerFailedTask
	for _, rec := range records {
		// tx_variables를 JSON 문자열로 변환
		varsJSON, err := json.Marshal(rec["tx_variables"])
		if err != nil {
			varsJSON = []byte("{}")
		}

		result = append(result, &cvpb.SyncerFailedTask{
			Id:              rec["id"].(uint64),
			CreatedAt:       rec["created_at"].(string),
			TxUuid:          rec["tx_uuid"].(string),
			TxNetwork:       rec["tx_network"].(string),
			TxCurrency:      rec["tx_currency"].(string),
			TxType:          uint32(rec["tx_type"].(uint8)),
			TxMessage:       rec["tx_message"].(string),
			TxVariablesJson: string(varsJSON),
			Reason:          rec["reason"].(string),
		})
	}

	return &cvpb.GetFailedTasksResponse{
		Tasks: result,
	}, nil
}
