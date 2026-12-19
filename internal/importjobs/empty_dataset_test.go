package importjobs

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"sentence-api/internal/importer"
	"sentence-api/internal/web/store"
)

func TestManagerConfirmsNativeImportWithoutSentences(t *testing.T) {
	const owner = 7
	for _, tc := range []struct {
		name          string
		input         string
		newCategories uint64
	}{
		{"category only", `{"categories":[{"code":"original","name":"原创","sort_order":7}],"sentences":[]}`, 1},
		{"empty export", `{"categories":[],"sentences":[]}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			f := newManagerFixture(t, time.Minute, nil)
			st := store.New(f.db)
			before, err := st.DatasetVersion(ctx)
			if err != nil {
				t.Fatal(err)
			}
			job, err := f.m.Upload(ctx, owner, importer.FormatNative, strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			preview := waitJob(t, f.m, owner, job.ID, "preview", "failed")
			if preview.Status != "preview" || !preview.HasResult || !preview.Result.DryRun || preview.Result.NewCategories != tc.newCategories || preview.Result.InputCount != 0 || preview.Result.NewSentences != 0 {
				t.Fatalf("unexpected preview: %+v", preview)
			}
			if uint64(len(preview.Categories)) != tc.newCategories {
				t.Fatalf("unexpected preview categories: %+v", preview.Categories)
			}
			if tc.newCategories > 0 && preview.Categories[0] != (CategoryChange{Code: "original", Name: "原创", Create: true}) {
				t.Fatalf("unexpected category mapping: %+v", preview.Categories[0])
			}
			if _, err = st.GetCategory(ctx, "original"); !errors.Is(err, store.ErrNotFound) {
				t.Fatalf("preview changed categories: %v", err)
			}
			if err = f.m.Confirm(ctx, owner, job.ID, job.Digest); err != nil {
				t.Fatal(err)
			}
			complete := waitJob(t, f.m, owner, job.ID, "complete", "failed")
			version := strconv.FormatUint(before+tc.newCategories, 10)
			if complete.Status != "complete" || !complete.HasResult || complete.Result.Changed != (tc.newCategories > 0) || complete.Result.NewCategories != tc.newCategories || complete.Result.NewSentences != 0 || complete.Result.DatasetVersionAfter == nil || *complete.Result.DatasetVersionAfter != version {
				t.Fatalf("unexpected result: %+v", complete)
			}
			if got, err := st.DatasetVersion(ctx); err != nil || got != before+tc.newCategories {
				t.Fatalf("database version=%d err=%v", got, err)
			}
		})
	}
}
