package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type BeneficiaryRepository interface {
	ListActive(ctx context.Context, ownerUserID int64) ([]domain.Beneficiary, error)
	Create(ctx context.Context, beneficiary domain.Beneficiary) (domain.Beneficiary, error)
	SoftDelete(ctx context.Context, ownerUserID, beneficiaryID int64) error
}

type BeneficiaryUseCase struct {
	beneficiaries BeneficiaryRepository
	accounts      AccountRepository
}

func NewBeneficiaryUseCase(beneficiaries BeneficiaryRepository, accounts AccountRepository) *BeneficiaryUseCase {
	return &BeneficiaryUseCase{beneficiaries: beneficiaries, accounts: accounts}
}

func (u *BeneficiaryUseCase) List(ctx context.Context, ownerUserID int64) ([]domain.Beneficiary, error) {
	beneficiaries, err := u.beneficiaries.ListActive(ctx, ownerUserID)
	if err != nil {
		return nil, fmt.Errorf("application: list beneficiaries: %w", err)
	}
	return beneficiaries, nil
}

func (u *BeneficiaryUseCase) Add(ctx context.Context, ownerUserID int64, name, accountNumber string) (domain.Beneficiary, error) {
	name = strings.TrimSpace(name)
	accountNumber = strings.TrimSpace(accountNumber)
	if name == "" || accountNumber == "" {
		return domain.Beneficiary{}, domain.ErrInvalidInput
	}

	recipient, err := u.accounts.FindByNumber(ctx, accountNumber)
	if err != nil {
		return domain.Beneficiary{}, fmt.Errorf("application: beneficiary recipient: %w", err)
	}
	ownerAccount, err := u.accounts.FindByUserID(ctx, ownerUserID)
	if err != nil {
		return domain.Beneficiary{}, fmt.Errorf("application: beneficiary owner: %w", err)
	}
	if recipient.ID == ownerAccount.ID {
		return domain.Beneficiary{}, domain.ErrSelfTransfer
	}

	beneficiary, err := u.beneficiaries.Create(ctx, domain.Beneficiary{
		OwnerUserID:   ownerUserID,
		Name:          name,
		AccountNumber: accountNumber,
	})
	if err != nil {
		return domain.Beneficiary{}, fmt.Errorf("application: create beneficiary: %w", err)
	}
	return beneficiary, nil
}

func (u *BeneficiaryUseCase) Delete(ctx context.Context, ownerUserID, beneficiaryID int64) error {
	if err := u.beneficiaries.SoftDelete(ctx, ownerUserID, beneficiaryID); err != nil {
		return fmt.Errorf("application: delete beneficiary: %w", err)
	}
	return nil
}
