package importer_test

import (
	"bytes"
	"context"
	"strconv"
	"testing"

	"sentence-api/internal/importer"
	"sentence-api/internal/testdb"
	"sentence-api/internal/web/store"
)

func TestPublicExportWithoutSentencesRoundTrip(t *testing.T) {
	ctx := context.Background()
	source := store.New(testdb.Open(t))
	dest := store.New(testdb.Open(t))
	export := func(st *store.Store) *store.PublicData {
		t.Helper()
		data, err := st.BuildPublicData(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	parse := func(doc *store.PublicData) importer.Dataset {
		t.Helper()
		data, err := importer.Parse(ctx, bytes.NewReader(doc.ExportJSON))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	empty := export(source)
	before := export(dest)
	if err := source.CreateCategory(ctx, "original", "原创", 7); err != nil {
		t.Fatal(err)
	}
	categoryOnly := export(source)
	data := parse(categoryOnly)
	if len(data.Categories) != 1 || len(data.Sentences) != 0 {
		t.Fatalf("expected a category without sentences, got %+v", data)
	}

	preview, err := importer.Run(ctx, dest.DB, data, true)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.DryRun || preview.Changed || preview.DatasetVersionAfter != nil || preview.NewCategories != 1 || preview.NewSentences != 0 || preview.InputCount != 0 {
		t.Fatalf("unexpected dry-run result: %+v", preview)
	}
	if got := export(dest); got.Version != before.Version || !bytes.Equal(got.ExportJSON, before.ExportJSON) {
		t.Fatalf("dry run changed destination: version=%d export=%s", got.Version, got.ExportJSON)
	}

	result, err := importer.Run(ctx, dest.DB, data, false)
	if err != nil {
		t.Fatal(err)
	}
	version := strconv.FormatUint(before.Version+1, 10)
	if !result.Changed || result.DatasetVersionAfter == nil || *result.DatasetVersionAfter != version || result.NewCategories != 1 || result.NewSentences != 0 || result.InputCount != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if got := export(dest); got.Version != before.Version+1 || !bytes.Equal(got.ExportJSON, categoryOnly.ExportJSON) {
		t.Fatalf("import did not restore category: version=%d export=%s", got.Version, got.ExportJSON)
	}

	result, err = importer.Run(ctx, dest.DB, parse(empty), false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed || result.NewCategories != 0 || result.NewSentences != 0 || result.DatasetVersionBefore != version || result.DatasetVersionAfter == nil || *result.DatasetVersionAfter != version {
		t.Fatalf("empty export should make no changes: %+v", result)
	}
	if got := export(dest); got.Version != before.Version+1 || !bytes.Equal(got.ExportJSON, categoryOnly.ExportJSON) {
		t.Fatalf("empty import changed destination: version=%d export=%s", got.Version, got.ExportJSON)
	}
}
