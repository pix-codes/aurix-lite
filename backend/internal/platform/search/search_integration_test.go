//go:build integration

package search

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestIntegrationSearchByBeneficiaryReferenceAndAmount(t *testing.T) {
	url := os.Getenv("TEST_OPENSEARCH_URL")
	if url == "" {
		t.Skip("TEST_OPENSEARCH_URL is not set")
	}
	client, err := New(url)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer client.Close()
	ctx := context.Background()
	if err := client.EnsureIndex(ctx); err != nil {
		t.Fatalf("EnsureIndex: %v", err)
	}

	document := Document{
		ID:              "search-test-transfer-1",
		ReferenceNumber: "REF-SEARCH-TEST-1",
		BeneficiaryName: "Searchable Person",
		AmountMinor:     12345,
		Currency:        "USD",
		Status:          "completed",
		AccountIDs:      []int64{777777},
		CreatedAt:       time.Now().UTC(),
	}
	if err := client.Index(ctx, document); err != nil {
		t.Fatalf("Index: %v", err)
	}

	for _, query := range []string{"Searchable Person", "REF-SEARCH-TEST-1", "123.45"} {
		var total int
		for attempt := 0; attempt < 10; attempt++ {
			_, total, err = client.Search(ctx, 777777, query, 1, 10)
			if err != nil {
				t.Fatalf("Search(%q): %v", query, err)
			}
			if total > 0 {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if total != 1 {
			t.Errorf("query %q found %d documents, want 1", query, total)
		}
	}

	if err := client.UpdateReview(ctx, document.ID, "flagged", 1, time.Now().UTC()); err != nil {
		t.Fatalf("UpdateReview: %v", err)
	}
	updated, _, err := client.Search(ctx, 777777, "Searchable Person", 1, 10)
	if err != nil {
		t.Fatalf("Search after review: %v", err)
	}
	if len(updated) != 1 || updated[0].ReviewStatus != "flagged" {
		t.Errorf("review status in search = %v, want flagged", updated)
	}

	_, total, err := client.Search(ctx, 888888, "Searchable Person", 1, 10)
	if err != nil {
		t.Fatalf("Search other account: %v", err)
	}
	if total != 0 {
		t.Errorf("other account found %d documents, want 0", total)
	}
}
