package admin_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"sentence-api/internal/importer"
	"sentence-api/internal/importjobs"
	"sentence-api/internal/testdb"
)

type importDetailService struct {
	importHTTPFake
	job importjobs.Job
}

func (s *importDetailService) Get(context.Context, uint64, string) (importjobs.Job, error) {
	return s.job, nil
}

func TestImportDetailDuplicateCounts(t *testing.T) {
	const first = `{"uuid":"75a45fd4-4f2f-45eb-80cb-6f0a7bcdfaf2","category":"x","content":"first"}`
	const second = `{"uuid":"75a45fd4-4f2f-45eb-80cb-6f0a7bcdfaf3","category":"x","content":"second"}`
	const datasetPrefix = `{"categories":[{"code":"x","name":"X"}],"sentences":[`

	for _, tt := range []struct {
		name                                       string
		input, existing                            string
		inputCount, fileDuplicates, added, skipped uint64
	}{
		{name: "first import", input: first, inputCount: 1, added: 1},
		{name: "duplicates in file", input: first + "," + second + "," + second, inputCount: 3, fileDuplicates: 1, added: 2},
		{name: "reimport", input: first + "," + second + "," + second, existing: first + "," + second, inputCount: 3, fileDuplicates: 1, skipped: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			db := testdb.Open(t)
			if tt.existing != "" {
				if _, err := importer.Import(ctx, db, strings.NewReader(datasetPrefix+tt.existing+`]}`), false); err != nil {
					t.Fatal(err)
				}
			}
			data, err := importer.Parse(ctx, strings.NewReader(datasetPrefix+tt.input+`]}`))
			if err != nil {
				t.Fatal(err)
			}
			service := &importDetailService{}
			env := setupEnvWithImports(t, service)
			env.login(t)
			for _, phase := range []struct {
				status string
				dryRun bool
			}{
				{status: "preview", dryRun: true},
				{status: "complete", dryRun: false},
			} {
				t.Run(phase.status, func(t *testing.T) {
					summary, err := importer.Run(t.Context(), db, data, phase.dryRun)
					if err != nil {
						t.Fatal(err)
					}
					service.job = importjobs.Job{ID: "job-1", Status: phase.status, HasResult: true, Result: summary}
					resp := env.do(t, http.MethodGet, "/admin/imports/job-1", nil, nil)
					defer resp.Body.Close()
					if resp.StatusCode != http.StatusOK {
						t.Fatalf("status=%d, want %d", resp.StatusCode, http.StatusOK)
					}
					body, err := io.ReadAll(resp.Body)
					if err != nil {
						t.Fatal(err)
					}
					want := fmt.Sprintf("<tr><td>%d</td><td>%d</td><td>%d</td><td>%d</td></tr>", tt.inputCount, tt.fileDuplicates, tt.added, tt.skipped)
					if !strings.Contains(string(body), want) {
						t.Errorf("import details missing count row %s", want)
					}
				})
			}
		})
	}
}
