package store_test

import (
	"context"
	"encoding/json"
	"net/netip"
	"testing"

	"sentence-api/internal/testdb"
	"sentence-api/internal/web/store"
)

func TestBuildPublicDataRecentUsesUpdatedSentenceContent(t *testing.T) {
	st := store.New(testdb.Open(t))
	ctx := context.Background()
	seedCategory(t, st, ctx)

	adminID, err := st.CreateAdmin(ctx, "recentadmin", "hash", nil)
	if err != nil {
		t.Fatal(err)
	}
	const nickname = "投稿昵称"
	subID, err := st.CreateSubmission(ctx, store.NewSubmission{
		Content: "投稿原文", CategoryCode: "original", Source: "出处", Author: "作者",
		Nickname: nickname, Contact: "c@example.com", ClientIP: netip.MustParseAddr("203.0.113.8"),
	}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	uuid, err := st.ApproveSubmission(ctx, subID, adminID, nil)
	if err != nil {
		t.Fatal(err)
	}
	submission, err := st.GetSubmission(ctx, subID)
	if err != nil {
		t.Fatal(err)
	}
	if submission.ReviewedAt == nil {
		t.Fatal("approved submission has no review time")
	}

	const updatedContent = "句库修改后的内容"
	if err = st.UpdateSentence(ctx, uuid, store.SentenceFields{
		Content: updatedContent, CategoryCode: "original", Source: "出处", Author: "作者",
	}); err != nil {
		t.Fatal(err)
	}
	public, err := st.BuildPublicData(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(public.Recent) != 1 || public.Recent[0].UUID != uuid {
		t.Fatalf("recent items = %+v, want one item for %s", public.Recent, uuid)
	}
	recent := public.Recent[0]
	if recent.Nickname != nickname || !recent.ReviewedAt.Equal(*submission.ReviewedAt) {
		t.Errorf("recent nickname and review time = (%q, %v), want (%q, %v)",
			recent.Nickname, recent.ReviewedAt, nickname, *submission.ReviewedAt)
	}
	var export struct {
		Sentences []struct {
			UUID    string `json:"uuid"`
			Content string `json:"content"`
		} `json:"sentences"`
	}
	if err = json.Unmarshal(public.ExportJSON, &export); err != nil {
		t.Fatal(err)
	}
	if len(export.Sentences) != 1 || export.Sentences[0].UUID != uuid {
		t.Fatalf("export sentences = %+v, want one item for %s", export.Sentences, uuid)
	}
	if exportedContent := export.Sentences[0].Content; recent.Content != updatedContent || exportedContent != updatedContent {
		t.Errorf("recent and exported content = (%q, %q), want both to be %q",
			recent.Content, exportedContent, updatedContent)
	}
}
