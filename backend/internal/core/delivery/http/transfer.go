package http

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type TransferDeps struct {
	Tokens    application.TokenManager
	Transfers *application.TransferUseCase
}

type transferRequest struct {
	BeneficiaryID int64  `json:"beneficiary_id"`
	AmountMinor   int64  `json:"amount_minor"`
	Currency      string `json:"currency_code"`
}

func RegisterTransferRoutes(app *fiber.App, deps TransferDeps) {
	group := app.Group("/api/v1/transfers", Authenticate(deps.Tokens), RequireRole(domain.RoleCustomer))
	group.Post("", createTransferHandler(deps.Transfers))
}

func createTransferHandler(transfers *application.TransferUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		var request transferRequest
		if err := c.Bind().JSON(&request); err != nil {
			return Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		}
		if request.BeneficiaryID <= 0 {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "beneficiary_id must be positive")
		}
		transfer, err := transfers.Transfer(
			c.Context(),
			authenticatedIdentity(c).UserID,
			request.BeneficiaryID,
			c.Get("Idempotency-Key"),
			request.AmountMinor,
			request.Currency,
		)
		if err != nil {
			return transferErrorResponse(c, err)
		}
		return JSON(c, fiber.StatusCreated, newTransferResponse(transfer, transfer.SourceAccountID))
	}
}

func transferErrorResponse(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return Fail(c, fiber.StatusBadRequest, "VALIDATION", "a valid Idempotency-Key header is required")
	case errors.Is(err, domain.ErrInvalidAmount):
		return Fail(c, fiber.StatusUnprocessableEntity, "INVALID_AMOUNT", "amount must be between 0.01 and 1000000.00 USD")
	case errors.Is(err, domain.ErrBeneficiaryMissing):
		return Fail(c, fiber.StatusNotFound, "BENEFICIARY_NOT_FOUND", "beneficiary not found")
	case errors.Is(err, domain.ErrAccountNotFound):
		return Fail(c, fiber.StatusNotFound, "ACCOUNT_NOT_FOUND", "account not found")
	case errors.Is(err, domain.ErrSelfTransfer):
		return Fail(c, fiber.StatusUnprocessableEntity, "SELF_TRANSFER", "sender and recipient must differ")
	case errors.Is(err, domain.ErrInsufficientFunds):
		return Fail(c, fiber.StatusUnprocessableEntity, "INSUFFICIENT_FUNDS", "insufficient balance")
	case errors.Is(err, domain.ErrIdempotencyConflict):
		return Fail(c, fiber.StatusConflict, "IDEMPOTENCY_CONFLICT", "idempotency key was used with a different request")
	case errors.Is(err, domain.ErrCurrencyMismatch):
		return Fail(c, fiber.StatusUnprocessableEntity, "CURRENCY_MISMATCH", "account and transfer currencies must match")
	case errors.Is(err, domain.ErrBalanceOverflow):
		return Fail(c, fiber.StatusUnprocessableEntity, "BALANCE_OVERFLOW", "recipient balance would overflow")
	default:
		return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not complete transfer")
	}
}
