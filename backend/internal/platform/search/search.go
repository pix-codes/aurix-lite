package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v4"
	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const IndexName = "transactions-v1"

const indexMapping = `{
	"mappings": {"properties": {
		"beneficiary_name": {"type": "text"},
		"reference_number": {"type": "keyword"},
		"amount_minor": {"type": "long"},
		"currency": {"type": "keyword"},
		"status": {"type": "keyword"},
		"review_status": {"type": "keyword"},
		"created_at": {"type": "date"},
		"source_account_id": {"type": "long"},
		"destination_account_id": {"type": "long"},
		"account_ids": {"type": "long"}
	}}
}`

type Document struct {
	ID                   string    `json:"id"`
	ReferenceNumber      string    `json:"reference_number"`
	BeneficiaryName      string    `json:"beneficiary_name"`
	AmountMinor          int64     `json:"amount_minor"`
	Currency             string    `json:"currency"`
	Status               string    `json:"status"`
	ReviewStatus         string    `json:"review_status"`
	SourceAccountID      int64     `json:"source_account_id"`
	DestinationAccountID int64     `json:"destination_account_id"`
	AccountIDs           []int64   `json:"account_ids"`
	CreatedAt            time.Time `json:"created_at"`
}

type Client struct {
	api *opensearchapi.Client
}

func (c *Client) Close() error {
	return c.api.Close()
}

func New(url string) (*Client, error) {
	client, err := opensearch.NewClient(opensearch.Config{Addresses: []string{url}})
	if err != nil {
		return nil, fmt.Errorf("search: create client: %w", err)
	}
	return &Client{api: opensearchapi.NewFromClient(client)}, nil
}

func NewDocument(transfer domain.Transfer) Document {
	return Document{
		ID:                   transfer.ID,
		ReferenceNumber:      transfer.ReferenceNumber,
		BeneficiaryName:      transfer.BeneficiaryName,
		AmountMinor:          transfer.Amount.AmountMinor,
		Currency:             transfer.Amount.Currency,
		Status:               string(transfer.Status),
		ReviewStatus:         string(transfer.ReviewStatus),
		SourceAccountID:      transfer.SourceAccountID,
		DestinationAccountID: transfer.DestinationAccountID,
		AccountIDs:           []int64{transfer.SourceAccountID, transfer.DestinationAccountID},
		CreatedAt:            transfer.CreatedAt,
	}
}

func (c *Client) EnsureIndex(ctx context.Context) error {
	_, err := c.api.Indices.Create(ctx, opensearchapi.IndicesCreateReq{
		Index: IndexName,
		Body:  strings.NewReader(indexMapping),
	})
	if err != nil && !strings.Contains(err.Error(), "already_exists") {
		return fmt.Errorf("search: create index: %w", err)
	}
	return nil
}

func (c *Client) Index(ctx context.Context, document Document) error {
	data, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("search: encode document: %w", err)
	}
	_, err = c.api.Index(ctx, opensearchapi.IndexReq{
		Index:      IndexName,
		DocumentID: document.ID,
		Body:       bytes.NewReader(data),
	})
	if err != nil {
		return fmt.Errorf("search: index document: %w", err)
	}
	return nil
}

func (c *Client) IndexTransfer(ctx context.Context, transfer domain.Transfer) error {
	return c.Index(ctx, NewDocument(transfer))
}

func (c *Client) UpdateReview(ctx context.Context, transferID string, status domain.ReviewStatus, reviewedBy int64, reviewedAt time.Time) error {
	fields := map[string]any{
		"review_status": string(status),
		"reviewed_by":   reviewedBy,
		"reviewed_at":   reviewedAt,
	}
	body, err := json.Marshal(map[string]any{"doc": fields, "upsert": fields})
	if err != nil {
		return fmt.Errorf("search: encode review update: %w", err)
	}
	_, err = c.api.Update(ctx, opensearchapi.UpdateReq{
		Index:      IndexName,
		DocumentID: transferID,
		Body:       bytes.NewReader(body),
		Params:     opensearchapi.UpdateParams{Refresh: "true"},
	})
	if err != nil {
		return fmt.Errorf("search: update review: %w", err)
	}
	return nil
}

func (c *Client) Search(ctx context.Context, accountID int64, query string, page, pageSize int) ([]domain.Transfer, int, error) {
	should := []any{
		map[string]any{"match": map[string]any{"beneficiary_name": map[string]any{"query": query, "fuzziness": "AUTO"}}},
		map[string]any{"term": map[string]any{"reference_number": query}},
	}
	if amount, ok := parseAmountQuery(query); ok {
		should = append(should, map[string]any{"term": map[string]any{"amount_minor": amount}})
	}
	body, err := json.Marshal(map[string]any{
		"query": map[string]any{"bool": map[string]any{
			"should":               should,
			"minimum_should_match": 1,
			"filter":               []any{map[string]any{"terms": map[string]any{"account_ids": []int64{accountID}}}},
		}},
		"sort": []any{map[string]any{"created_at": "desc"}},
		"from": (page - 1) * pageSize,
		"size": pageSize,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("search: encode query: %w", err)
	}

	resp, err := c.api.Search(ctx, &opensearchapi.SearchReq{
		Indices: []string{IndexName},
		Body:    bytes.NewReader(body),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", domain.ErrSearchUnavailable, err)
	}

	transfers := make([]domain.Transfer, 0, len(resp.Hits.Hits))
	for _, hit := range resp.Hits.Hits {
		var document Document
		if err := json.Unmarshal(hit.Source, &document); err != nil {
			return nil, 0, fmt.Errorf("search: decode hit: %w", err)
		}
		transfers = append(transfers, domain.Transfer{
			ID:                   document.ID,
			ReferenceNumber:      document.ReferenceNumber,
			BeneficiaryName:      document.BeneficiaryName,
			Amount:               domain.Money{AmountMinor: document.AmountMinor, Currency: document.Currency},
			Status:               domain.TransferStatus(document.Status),
			ReviewStatus:         domain.ReviewStatus(document.ReviewStatus),
			SourceAccountID:      document.SourceAccountID,
			DestinationAccountID: document.DestinationAccountID,
			CreatedAt:            document.CreatedAt,
		})
	}
	return transfers, resp.Hits.Total.Value, nil
}

func parseAmountQuery(raw string) (int64, bool) {
	if strings.Contains(raw, ".") {
		parts := strings.SplitN(raw, ".", 2)
		if len(parts[1]) != 2 {
			return 0, false
		}
		major, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || major < 0 {
			return 0, false
		}
		minor, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || minor < 0 || minor > 99 {
			return 0, false
		}
		return major*100 + minor, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		return 0, false
	}
	return value, true
}
