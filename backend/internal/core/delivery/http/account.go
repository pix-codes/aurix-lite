package http

import (
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type AccountDeps struct {
	Tokens        application.TokenManager
	Dashboard     *application.DashboardUseCase
	Beneficiaries *application.BeneficiaryUseCase
}

type beneficiaryRequest struct {
	Name          string `json:"name"`
	AccountNumber string `json:"account_number"`
}

type transferResponse struct {
	ID              string    `json:"id"`
	ReferenceNumber string    `json:"reference_number"`
	BeneficiaryName string    `json:"beneficiary_name"`
	AmountMinor     int64     `json:"amount_minor"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	ReviewStatus    string    `json:"review_status"`
	Direction       string    `json:"direction"`
	CreatedAt       time.Time `json:"created_at"`
}

func RegisterAccountRoutes(app *fiber.App, deps AccountDeps) {
	dashboard := app.Group("/api/v1/dashboard", Authenticate(deps.Tokens), RequireRole(domain.RoleCustomer))
	dashboard.Get("", dashboardHandler(deps.Dashboard))

	beneficiaries := app.Group("/api/v1/beneficiaries", Authenticate(deps.Tokens), RequireRole(domain.RoleCustomer))
	beneficiaries.Get("", listBeneficiariesHandler(deps.Beneficiaries))
	beneficiaries.Post("", addBeneficiaryHandler(deps.Beneficiaries))
	beneficiaries.Delete("/:id", deleteBeneficiaryHandler(deps.Beneficiaries))
}

func dashboardHandler(dashboard *application.DashboardUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		result, err := dashboard.Get(c.Context(), authenticatedIdentity(c).UserID)
		if err != nil {
			return accountError(c, err)
		}
		transactions := make([]transferResponse, 0, len(result.RecentTransfers))
		for _, transfer := range result.RecentTransfers {
			transactions = append(transactions, newTransferResponse(transfer, result.Account.ID))
		}
		return JSON(c, fiber.StatusOK, fiber.Map{
			"account": fiber.Map{
				"number":        result.Account.Number,
				"currency":      result.Account.Currency,
				"balance_minor": result.Account.BalanceMinor,
			},
			"recent_transactions": transactions,
		})
	}
}

func listBeneficiariesHandler(beneficiaries *application.BeneficiaryUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		items, err := beneficiaries.List(c.Context(), authenticatedIdentity(c).UserID)
		if err != nil {
			return beneficiaryError(c, err)
		}
		response := make([]fiber.Map, 0, len(items))
		for _, item := range items {
			response = append(response, beneficiaryResponse(item))
		}
		return JSON(c, fiber.StatusOK, fiber.Map{"items": response})
	}
}

func addBeneficiaryHandler(beneficiaries *application.BeneficiaryUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		var request beneficiaryRequest
		if err := c.Bind().JSON(&request); err != nil {
			return Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		}
		beneficiary, err := beneficiaries.Add(
			c.Context(), authenticatedIdentity(c).UserID, request.Name, request.AccountNumber,
		)
		if err != nil {
			return beneficiaryError(c, err)
		}
		return JSON(c, fiber.StatusCreated, beneficiaryResponse(beneficiary))
	}
}

func deleteBeneficiaryHandler(beneficiaries *application.BeneficiaryUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "beneficiary id must be an integer")
		}
		if err := beneficiaries.Delete(c.Context(), authenticatedIdentity(c).UserID, id); err != nil {
			return beneficiaryError(c, err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	}
}

func beneficiaryResponse(beneficiary domain.Beneficiary) fiber.Map {
	return fiber.Map{
		"id":             beneficiary.ID,
		"name":           beneficiary.Name,
		"account_number": beneficiary.AccountNumber,
		"created_at":     beneficiary.CreatedAt,
	}
}

func newTransferResponse(transfer domain.Transfer, accountID int64) transferResponse {
	direction := "credit"
	if transfer.SourceAccountID == accountID {
		direction = "debit"
	}
	return transferResponse{
		ID:              transfer.ID,
		ReferenceNumber: transfer.ReferenceNumber,
		BeneficiaryName: transfer.BeneficiaryName,
		AmountMinor:     transfer.Amount.AmountMinor,
		Currency:        transfer.Amount.Currency,
		Status:          string(transfer.Status),
		ReviewStatus:    string(transfer.ReviewStatus),
		Direction:       direction,
		CreatedAt:       transfer.CreatedAt,
	}
}

func accountError(c fiber.Ctx, err error) error {
	if errors.Is(err, domain.ErrAccountNotFound) {
		return Fail(c, fiber.StatusNotFound, "ACCOUNT_NOT_FOUND", "account not found")
	}
	return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not complete request")
}

func beneficiaryError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return Fail(c, fiber.StatusBadRequest, "VALIDATION", "name and account number are required")
	case errors.Is(err, domain.ErrAccountNotFound):
		return Fail(c, fiber.StatusUnprocessableEntity, "ACCOUNT_NOT_FOUND", "beneficiary account does not exist")
	case errors.Is(err, domain.ErrSelfTransfer):
		return Fail(c, fiber.StatusUnprocessableEntity, "SELF_TRANSFER", "cannot add your own account as a beneficiary")
	case errors.Is(err, domain.ErrDuplicateBeneficiary):
		return Fail(c, fiber.StatusConflict, "DUPLICATE_BENEFICIARY", "beneficiary already exists")
	case errors.Is(err, domain.ErrBeneficiaryMissing):
		return Fail(c, fiber.StatusNotFound, "BENEFICIARY_NOT_FOUND", "beneficiary not found")
	default:
		return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not complete request")
	}
}
