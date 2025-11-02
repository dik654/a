package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/queue/repository"
	cvpb "fm-go-rpc/pkg/web_facade"
	"fmt"
)

func (s *WebFacadeServer) PostAdminRequeueFailedTasks(
	ctx context.Context,
	req *cvpb.PostAdminRequeueFailedTasksRequest,
) (*cvpb.PostAdminRequeueFailedTasksResponse, error) {

	if len(req.Ids) == 0 {
		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("request id length is 0")))
	}

	err := repository.RequeueFailedTasksBatch(ctx, req.Ids)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	return &cvpb.PostAdminRequeueFailedTasksResponse{}, nil
}
