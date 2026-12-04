package http

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type TransactionDeps struct {
	Tokens  application.TokenManager
	History *application.HistoryUseCase
	Reviews *application.ReviewUseCase
}

type reviewRequest struct {
	Action string `json:"action"`
}

func RegisterTransactionRoutes(app *fiber.App, deps TransactionDeps) {
	customer := app.Group("/api/v1/transactions", Authenticate(deps.Tokens), RequireRole(domain.RoleCustomer))
	customer.Get("", customerHistoryHandler(deps.History))

	staff := app.Group("/api/v1/staff/transactions", Authenticate(deps.Tokens), RequireRole(domain.RoleStaff))
	staff.Get("", staffHistoryHandler(deps.History))
	staff.Patch("/:id/review", reviewTransferHandler(deps.Reviews))
}

func customerHistoryHandler(history *application.HistoryUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		page, pageSize, err := paginationParameters(c)
		if err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "invalid pagination parameters")
		}
		if query := strings.TrimSpace(c.Query("q")); query != "" {
			result, err := history.Search(c.Context(), authenticatedIdentity(c).UserID, query, page, pageSize)
			if err != nil {
				return historyError(c, err)
			}
			items := make([]transferResponse, 0, len(result.Items))
			for _, transfer := range result.Items {
				items = append(items, newTransferResponse(transfer, result.AccountID))
			}
			return JSON(c, fiber.StatusOK, transactionListResponse(result, items))
		}
		result, err := history.CustomerHistory(c.Context(), authenticatedIdentity(c).UserID, page, pageSize)
		if err != nil {
			return historyError(c, err)
		}
		items := make([]transferResponse, 0, len(result.Items))
		for _, transfer := range result.Items {
			items = append(items, newTransferResponse(transfer, result.AccountID))
		}
		return JSON(c, fiber.StatusOK, transactionListResponse(result, items))
	}
}

func staffHistoryHandler(history *application.HistoryUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		page, pageSize, err := paginationParameters(c)
		if err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "invalid pagination parameters")
		}
		filters := application.TransactionFilters{Page: page, PageSize: pageSize}
		if filters.From, err = dateFilter(c.Query("from"), false); err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "from must be YYYY-MM-DD")
		}
		if filters.To, err = dateFilter(c.Query("to"), true); err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "to must be YYYY-MM-DD")
		}
		if status := c.Query("status"); status != "" {
			value := domain.TransferStatus(status)
			filters.Status = &value
		}
		if filters.MinAmount, err = optionalAmount(c.Query("min_amount")); err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "min_amount must be a non-negative integer")
		}
		if filters.MaxAmount, err = optionalAmount(c.Query("max_amount")); err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "max_amount must be a non-negative integer")
		}

		result, err := history.StaffHistory(c.Context(), filters)
		if err != nil {
			return historyError(c, err)
		}
		items := make([]fiber.Map, 0, len(result.Items))
		for _, transfer := range result.Items {
			items = append(items, staffTransferResponse(transfer))
		}
		return JSON(c, fiber.StatusOK, fiber.Map{
			"items": items, "page": result.Page, "page_size": result.PageSize, "total": result.Total,
		})
	}
}

func reviewTransferHandler(reviews *application.ReviewUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		transferID, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "transfer id must be a UUID")
		}
		var request reviewRequest
		if err := c.Bind().JSON(&request); err != nil {
			return Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		}
		transfer, err := reviews.Review(
			c.Context(), authenticatedIdentity(c).UserID, transferID.String(), domain.ReviewAction(request.Action),
		)
		if err != nil {
			return reviewError(c, err)
		}
		return JSON(c, fiber.StatusOK, staffTransferResponse(transfer))
	}
}

func paginationParameters(c fiber.Ctx) (int, int, error) {
	page, pageSize := 1, 0
	var err error
	if raw := c.Query("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
	}
	if raw := c.Query("page_size"); raw != "" {
		pageSize, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
	}
	return page, pageSize, nil
}

func dateFilter(raw string, nextDay bool) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := time.ParseInLocation("2006-01-02", raw, time.UTC)
	if err != nil {
		return nil, err
	}
	if nextDay {
		value = value.AddDate(0, 0, 1)
	}
	return &value, nil
}

func optionalAmount(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		return nil, errors.New("invalid amount")
	}
	return &value, nil
}

func transactionListResponse(result application.TransactionList, items []transferResponse) fiber.Map {
	return fiber.Map{
		"items": items, "page": result.Page, "page_size": result.PageSize, "total": result.Total,
	}
}

func staffTransferResponse(transfer domain.Transfer) fiber.Map {
	return fiber.Map{
		"id":                     transfer.ID,
		"reference_number":       transfer.ReferenceNumber,
		"source_account_id":      transfer.SourceAccountID,
		"destination_account_id": transfer.DestinationAccountID,
		"beneficiary_name":       transfer.BeneficiaryName,
		"amount_minor":           transfer.Amount.AmountMinor,
		"currency":               transfer.Amount.Currency,
		"status":                 transfer.Status,
		"review_status":          transfer.ReviewStatus,
		"reviewed_by":            transfer.ReviewedBy,
		"reviewed_at":            transfer.ReviewedAt,
		"created_at":             transfer.CreatedAt,
	}
}

func historyError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return Fail(c, fiber.StatusBadRequest, "VALIDATION", "invalid history filters")
	case errors.Is(err, domain.ErrAccountNotFound):
		return Fail(c, fiber.StatusNotFound, "ACCOUNT_NOT_FOUND", "account not found")
	case errors.Is(err, domain.ErrSearchUnavailable):
		return Fail(c, fiber.StatusServiceUnavailable, "SEARCH_UNAVAILABLE", "transaction search is temporarily unavailable")
	default:
		return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not list transactions")
	}
}

func reviewError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return Fail(c, fiber.StatusBadRequest, "VALIDATION", "action must be flag or approve")
	case errors.Is(err, domain.ErrTransferNotFound):
		return Fail(c, fiber.StatusNotFound, "TRANSFER_NOT_FOUND", "transfer not found")
	case errors.Is(err, domain.ErrInvalidReviewTransition):
		return Fail(c, fiber.StatusConflict, "INVALID_REVIEW_TRANSITION", "review action is not valid for the current status")
	default:
		return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not review transfer")
	}
}
