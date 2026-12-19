package store_test

import (
	"context"
	"errors"
	"testing"

	"sentence-api/internal/testdb"
	"sentence-api/internal/web/store"
)

func TestGetSentenceMissingUUID(t *testing.T) {
	st := store.New(testdb.Open(t))
	const uuid = "550e8400-e29b-41d4-a716-446655440000"
	if _, err := st.GetSentence(context.Background(), uuid); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetSentence(%q) error = %v, want ErrNotFound", uuid, err)
	}
}

func TestGetSentenceScanError(t *testing.T) {
	db := testdb.Open(t)
	st := store.New(db)
	ctx := context.Background()
	seedCategory(t, st, ctx)
	uuid, err := st.CreateSentence(ctx, store.SentenceFields{
		Content: "句子", CategoryCode: "original", Author: "作者",
	})
	if err != nil {
		t.Fatal(err)
	}
	// SQLite permits negative integers, but scanning one into Sentence.Length fails.
	if _, err := db.ExecContext(ctx, "UPDATE sentences SET length = -1 WHERE uuid = ?", uuid); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetSentence(ctx, uuid); err == nil || errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetSentence(%q) error = %v, want a scan error", uuid, err)
	}
}
