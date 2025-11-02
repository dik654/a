package errs

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func MapToGRPCError(err error) error {
	switch {
	case errors.Is(err, ErrDBNotFound):
		return status.Errorf(codes.NotFound, err.Error())

	case errors.Is(err, ErrDBDuplicate),
		errors.Is(err, ErrConflict):
		return status.Errorf(codes.AlreadyExists, err.Error())

	case errors.Is(err, ErrUnauthenticated),
		errors.Is(err, ErrRESTUnauthorized):
		return status.Errorf(codes.Unauthenticated, err.Error())

	case errors.Is(err, ErrPermissionDenied):
		return status.Errorf(codes.PermissionDenied, err.Error())

	case errors.Is(err, ErrInvalidInput),
		errors.Is(err, ErrValidationFailed):
		return status.Errorf(codes.InvalidArgument, err.Error())

	case errors.Is(err, ErrPreconditionFailed),
		errors.Is(err, ErrChainTxConfirm),
		errors.Is(err, ErrChainGasEstimate),
		errors.Is(err, ErrDBQuery),
		errors.Is(err, ErrRESTDecode):
		return status.Errorf(codes.FailedPrecondition, err.Error())

	case errors.Is(err, ErrDBConnection),
		errors.Is(err, ErrChainConnection),
		errors.Is(err, ErrRESTRequest):
		return status.Errorf(codes.Unavailable, err.Error())

	case errors.Is(err, ErrInternal),
		errors.Is(err, ErrTimeout),
		errors.Is(err, ErrUnexpected):
		return status.Errorf(codes.Internal, err.Error())

	default:
		return status.Errorf(codes.Unknown, fmt.Sprintf("unknown error: %v", err))
	}
}
