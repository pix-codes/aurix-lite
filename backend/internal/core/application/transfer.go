package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const transferMaxAttempts = 3

type TransferCommand struct {
	SourceUserID       int64
	BeneficiaryID      int64
	IdempotencyKey     string
	Amount             domain.Money
	RequestFingerprint string
}

type TransferExecutor interface {
	Execute(ctx context.Context, command TransferCommand) (domain.Transfer, error)
}

type DashboardInvalidator interface {
	Invalidate(ctx context.Context, userIDs ...int64) error
}

type TransferUseCase struct {
	executor TransferExecutor
	cache    DashboardInvalidator
}

func NewTransferUseCase(executor TransferExecutor, cache DashboardInvalidator) *TransferUseCase {
	return &TransferUseCase{executor: executor, cache: cache}
}

func (u *TransferUseCase) Transfer(
	ctx context.Context,
	sourceUserID, beneficiaryID int64,
	idempotencyKey string,
	amountMinor int64,
	currency string,
) (domain.Transfer, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 64 {
		return domain.Transfer{}, domain.ErrInvalidInput
	}
	amount, err := domain.NewMoney(amountMinor, currency)
	if err != nil {
		return domain.Transfer{}, err
	}

	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s", beneficiaryID, amountMinor, currency)))
	command := TransferCommand{
		SourceUserID:       sourceUserID,
		BeneficiaryID:      beneficiaryID,
		IdempotencyKey:     idempotencyKey,
		Amount:             amount,
		RequestFingerprint: hex.EncodeToString(fingerprint[:]),
	}

	var transfer domain.Transfer
	for attempt := 0; attempt < transferMaxAttempts; attempt++ {
		transfer, err = u.executor.Execute(ctx, command)
		if !errors.Is(err, domain.ErrTransactionConflict) {
			if err == nil && transfer.SourceUserID > 0 && transfer.DestinationUserID > 0 {
				_ = u.cache.Invalidate(ctx, transfer.SourceUserID, transfer.DestinationUserID)
			}
			return transfer, err
		}
		if attempt < transferMaxAttempts-1 {
			time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
		}
	}
	return domain.Transfer{}, err
}
