package handler

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/queue/repository"
	cvpb "fm-go-rpc/pkg/web_facade"
)

func (s *WebFacadeServer) PostAdminRequeueAllFailedTasks(
	ctx context.Context,
	req *cvpb.PostAdminRequeueAllFailedTasksRequest,
) (*cvpb.PostAdminRequeueAllFailedTasksResponse, error) {

	err := repository.RequeueAllFailedTasks(ctx)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	return &cvpb.PostAdminRequeueAllFailedTasksResponse{}, nil
}
