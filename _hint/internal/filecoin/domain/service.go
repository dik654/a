package domain

import (
	"bytes"
	"context"
	"fmt"

	filecoin_models "fm-go-rpc/internal/chains/filecoin/models"
	"fm-go-rpc/internal/chains/filecoin/repository"
	filecoinrpc "fm-go-rpc/internal/chains/filecoin/rpc"
	queue_models "fm-go-rpc/internal/queue/models"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
)

type operation string

const (
	opPropose operation = "propose"
	opApprove operation = "approve"
	opReject  operation = "reject"
	opGeneral operation = "general"
)

type handlerEntry struct {
	op       operation
	handlers filecoin_models.FilTxHandlerSet
}

// HandlerRegistry maps queue transaction types to their processing logic.
type HandlerRegistry map[queue_models.TxType]handlerEntry

// Service coordinates Filecoin receipt handling using the provided repository and RPC helpers.
type Service struct {
	repo     repository.Repository
	rpc      filecoinrpc.Client
	handlers HandlerRegistry
}

func NewService(repo repository.Repository, rpcClient filecoinrpc.Client, handlers HandlerRegistry) *Service {
	return &Service{
		repo:     repo,
		rpc:      rpcClient,
		handlers: handlers,
	}
}

func (s *Service) ProcessReceipt(ctx context.Context, task queue_models.SyncerTask, receipt *lotustypes.MessageReceipt) error {
	entry, ok := s.handlers[queue_models.TxType(task.TxType)]
	if !ok {
		return fmt.Errorf("filecoin domain: handler not registered for tx type %d", task.TxType)
	}

	switch entry.op {
	case opPropose:
		return s.handlePropose(ctx, task, receipt, entry.handlers)
	case opApprove:
		return s.handleApprove(ctx, task, receipt, entry.handlers)
	case opReject:
		return s.handleReject(ctx, task, receipt, entry.handlers)
	case opGeneral:
		return s.handleGeneral(ctx, task, receipt, entry.handlers)
	default:
		return fmt.Errorf("filecoin domain: unsupported operation %s", entry.op)
	}
}

// HandleReceiptLookupFailure persists state to move the task into the failed bucket when the receipt lookup failed.
func (s *Service) HandleReceiptLookupFailure(ctx context.Context, task queue_models.SyncerTask, cause error) error {
	if !task.TxMessage.Valid {
		return fmt.Errorf("filecoin domain: missing tx hash for task uuid=%s", task.TxUuid)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("filecoin domain: begin tx for lookup failure: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if err := s.repo.InsertFailedTask(ctx, tx, task, "check filecoin message status failed"); err != nil {
		return fmt.Errorf("filecoin domain: insert failed task after lookup failure: %w", err)
	}
	if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
		return fmt.Errorf("filecoin domain: delete task after lookup failure: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("filecoin domain: commit lookup failure tx: %w", err)
	}
	committed = true
	return nil
}

func (s *Service) handlePropose(ctx context.Context, task queue_models.SyncerTask, receipt *lotustypes.MessageReceipt, handlers filecoin_models.FilTxHandlerSet) error {
	if !task.TxMessage.Valid {
		return fmt.Errorf("filecoin domain: propose handler missing tx hash for task uuid=%s", task.TxUuid)
	}

	var proposeReturn multisig.ProposeReturn
	if err := proposeReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return)); err != nil {
		return fmt.Errorf("filecoin domain: propose decode cbor: %w", err)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("filecoin domain: propose begin tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if receipt.ExitCode == 0 {
		if _, err := handlers.OnSuccess(ctx, tx, receipt, &proposeReturn, nil, nil, task); err != nil {
			return fmt.Errorf("filecoin domain: propose success handler: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: propose delete task: %w", err)
		}
	} else {
		reason, handlerErr := handlers.OnFailure(ctx, tx, receipt, &proposeReturn, nil, nil, task)
		if handlerErr != nil {
			return fmt.Errorf("filecoin domain: propose failure handler: %w", handlerErr)
		}
		if err := s.repo.InsertFailedTask(ctx, tx, task, reason); err != nil {
			return fmt.Errorf("filecoin domain: propose insert failed task: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: propose delete task: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("filecoin domain: propose commit: %w", err)
	}
	committed = true
	return nil
}

func (s *Service) handleApprove(ctx context.Context, task queue_models.SyncerTask, receipt *lotustypes.MessageReceipt, handlers filecoin_models.FilTxHandlerSet) error {
	if !task.TxMessage.Valid {
		return fmt.Errorf("filecoin domain: approve handler missing tx hash for task uuid=%s", task.TxUuid)
	}

	var approveReturn multisig.ApproveReturn
	if err := approveReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return)); err != nil {
		return fmt.Errorf("filecoin domain: approve decode cbor: %w", err)
	}

	var ethReturnBytes []byte
	if receipt.Return != nil {
		decoded, err := s.rpc.DecodeReturn(receipt.Return)
		if err != nil {
			return fmt.Errorf("filecoin domain: approve decode return: %w", err)
		}
		ethReturnBytes = decoded
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("filecoin domain: approve begin tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if receipt.ExitCode == 0 {
		if _, err := handlers.OnSuccess(ctx, tx, receipt, nil, &approveReturn, ethReturnBytes, task); err != nil {
			return fmt.Errorf("filecoin domain: approve success handler: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: approve delete task: %w", err)
		}
	} else {
		reason, handlerErr := handlers.OnFailure(ctx, tx, receipt, nil, &approveReturn, ethReturnBytes, task)
		if handlerErr != nil {
			return fmt.Errorf("filecoin domain: approve failure handler: %w", handlerErr)
		}
		if err := s.repo.InsertFailedTask(ctx, tx, task, reason); err != nil {
			return fmt.Errorf("filecoin domain: approve insert failed task: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: approve delete task: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("filecoin domain: approve commit: %w", err)
	}
	committed = true
	return nil
}

func (s *Service) handleReject(ctx context.Context, task queue_models.SyncerTask, receipt *lotustypes.MessageReceipt, handlers filecoin_models.FilTxHandlerSet) error {
	if !task.TxMessage.Valid {
		return fmt.Errorf("filecoin domain: reject handler missing tx hash for task uuid=%s", task.TxUuid)
	}

	var ethReturnBytes []byte
	if receipt.Return != nil {
		decoded, err := s.rpc.DecodeReturn(receipt.Return)
		if err != nil {
			return fmt.Errorf("filecoin domain: reject decode return: %w", err)
		}
		ethReturnBytes = decoded
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("filecoin domain: reject begin tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if receipt.ExitCode == 0 {
		if _, err := handlers.OnSuccess(ctx, tx, receipt, nil, nil, ethReturnBytes, task); err != nil {
			return fmt.Errorf("filecoin domain: reject success handler: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: reject delete task: %w", err)
		}
	} else {
		reason, handlerErr := handlers.OnFailure(ctx, tx, receipt, nil, nil, ethReturnBytes, task)
		if handlerErr != nil {
			return fmt.Errorf("filecoin domain: reject failure handler: %w", handlerErr)
		}
		if err := s.repo.InsertFailedTask(ctx, tx, task, reason); err != nil {
			return fmt.Errorf("filecoin domain: reject insert failed task: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: reject delete task: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("filecoin domain: reject commit: %w", err)
	}
	committed = true
	return nil
}

func (s *Service) handleGeneral(ctx context.Context, task queue_models.SyncerTask, receipt *lotustypes.MessageReceipt, handlers filecoin_models.FilTxHandlerSet) error {
	if !task.TxMessage.Valid {
		return fmt.Errorf("filecoin domain: general handler missing tx hash for task uuid=%s", task.TxUuid)
	}

	var ethReturnBytes []byte
	if receipt.Return != nil {
		decoded, err := s.rpc.DecodeReturn(receipt.Return)
		if err != nil {
			return fmt.Errorf("filecoin domain: general decode return: %w", err)
		}
		ethReturnBytes = decoded
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("filecoin domain: general begin tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if receipt.ExitCode == 0 {
		if _, err := handlers.OnSuccess(ctx, tx, receipt, nil, nil, ethReturnBytes, task); err != nil {
			return fmt.Errorf("filecoin domain: general success handler: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: general delete task: %w", err)
		}
	} else {
		reason, handlerErr := handlers.OnFailure(ctx, tx, receipt, nil, nil, ethReturnBytes, task)
		if handlerErr != nil {
			return fmt.Errorf("filecoin domain: general failure handler: %w", handlerErr)
		}
		if err := s.repo.InsertFailedTask(ctx, tx, task, reason); err != nil {
			return fmt.Errorf("filecoin domain: general insert failed task: %w", err)
		}
		if err := s.repo.DeleteTaskByMessage(ctx, tx, task.TxMessage.String); err != nil {
			return fmt.Errorf("filecoin domain: general delete task: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("filecoin domain: general commit: %w", err)
	}
	committed = true
	return nil
}
