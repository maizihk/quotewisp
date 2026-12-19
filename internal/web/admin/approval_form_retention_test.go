package admin_test

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"sentence-api/internal/web/store"
)

func TestApprovalFormRetainsEditsAfterError(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		flash     string
		author    string
		duplicate bool
	}{
		{
			name:   "invalid author",
			status: http.StatusBadRequest,
			flash:  "invalid author",
			author: strings.Repeat("字", 129),
		},
		{
			name:      "duplicate sentence",
			status:    http.StatusConflict,
			flash:     "句库中已有相同语句，请拒绝",
			author:    `审核"作者"`,
			duplicate: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := setupEnv(t)
			ctx := context.Background()
			if err := env.store.CreateCategory(ctx, "edited", "审核分类", 2); err != nil {
				t.Fatal(err)
			}
			original := store.NewSubmission{
				Content: "投稿正文", CategoryCode: "original", Source: "投稿出处", Author: "投稿作者",
				Nickname: "投稿昵称", Contact: "submitter@example.com", ClientIP: netip.MustParseAddr("203.0.113.20"),
			}
			id, err := env.store.CreateSubmission(ctx, original, 1000)
			if err != nil {
				t.Fatal(err)
			}
			pending, err := env.store.GetSubmission(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			edits := store.SentenceFields{
				Content: "\n审核正文 <片段>", CategoryCode: "edited", Source: "审核出处 & 书名", Author: tt.author,
			}
			wantSentenceCount := 0
			if tt.duplicate {
				if _, err := env.store.CreateSentence(ctx, edits); err != nil {
					t.Fatal(err)
				}
				wantSentenceCount = 1
			}

			env.login(t)
			detailPath := "/admin/submissions/" + u64(id)
			approvePath := detailPath + "/approve"
			initial := approvalResponseBody(t, env.do(t, http.MethodGet, detailPath, nil, nil), http.StatusOK)
			assertApprovalFields(t, initial, store.SentenceFields{
				Content: original.Content, CategoryCode: original.CategoryCode, Source: original.Source, Author: original.Author,
			})
			form := url.Values{
				"csrf_token": {csrfFromPage(t, initial)},
				"content":    {edits.Content},
				"category":   {edits.CategoryCode},
				"source":     {edits.Source},
				"author":     {edits.Author},
			}
			failed := approvalResponseBody(t, env.do(t, http.MethodPost, approvePath, form, nil), tt.status)
			assertApprovalFields(t, failed, edits)
			for _, want := range []string{
				`<p class="flash">` + tt.flash + `</p>`,
				"<dt>内容</dt><dd>" + original.Content + "</dd>",
				"<dt>昵称</dt><dd>" + original.Nickname + "</dd>",
				"<dt>联系方式</dt><dd>" + original.Contact + "</dd>",
			} {
				if !strings.Contains(failed, want) {
					t.Errorf("error page missing %q", want)
				}
			}
			unchanged, err := env.store.GetSubmission(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(unchanged, pending) {
				t.Errorf("submission changed after failed approval: got %+v, want %+v", unchanged, pending)
			}
			_, count, err := env.store.ListSentences(ctx, store.SentenceFilter{CategoryCode: edits.CategoryCode})
			if err != nil || count != wantSentenceCount {
				t.Errorf("sentences after failed approval = %d, %v, want %d, nil", count, err, wantSentenceCount)
			}
			if count := env.onChange.Load(); count != 0 {
				t.Errorf("onChange after failed approval = %d, want 0", count)
			}

			if tt.duplicate {
				edits.Content += "，已消除重复"
				form.Set("content", edits.Content)
			} else {
				edits.Author = "更正后的作者"
				form.Set("author", edits.Author)
			}
			form.Set("csrf_token", csrfFromPage(t, failed))
			resp := env.do(t, http.MethodPost, approvePath, form, nil)
			approvalResponseBody(t, resp, http.StatusSeeOther)
			if location := resp.Header.Get("Location"); location != "/admin/submissions" {
				t.Errorf("successful approval redirect = %q", location)
			}
			approved, err := env.store.GetSubmission(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if approved.Status != store.SubmissionApproved || approved.SentenceUUID == "" {
				t.Fatalf("submission was not approved: %+v", approved)
			}
			sentence, err := env.store.GetSentence(ctx, approved.SentenceUUID)
			if err != nil {
				t.Fatal(err)
			}
			got := store.SentenceFields{
				Content: sentence.Content, CategoryCode: sentence.CategoryCode, Source: sentence.Source, Author: sentence.Author,
			}
			if got != edits {
				t.Errorf("approved sentence fields = %+v, want %+v", got, edits)
			}

			processed := approvalResponseBody(t, env.do(t, http.MethodGet, detailPath, nil, nil), http.StatusOK)
			conflict := approvalResponseBody(t, env.do(t, http.MethodPost, approvePath, form, nil), http.StatusConflict)
			for _, page := range []string{processed, conflict} {
				if strings.Contains(page, `action="`+approvePath+`"`) || strings.Contains(page, `action="`+detailPath+`/reject"`) {
					t.Error("processed submission has an approval or rejection form")
				}
				if !strings.Contains(page, `href="/admin/sentences/`+approved.SentenceUUID+`"`) {
					t.Error("processed submission is missing the approved sentence link")
				}
			}
		})
	}
}

func assertApprovalFields(t *testing.T, body string, fields store.SentenceFields) {
	t.Helper()
	for _, want := range []string{
		"<textarea name=\"content\" rows=\"4\" required>\n" + html.EscapeString(fields.Content) + "</textarea>",
		`<option value="` + fields.CategoryCode + `" selected>`,
		`<input name="source" value="` + html.EscapeString(fields.Source) + `">`,
		`<input name="author" value="` + html.EscapeString(fields.Author) + `">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("approval form missing %q", want)
		}
	}
}

func approvalResponseBody(t *testing.T, resp *http.Response, status int) string {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != status {
		t.Fatalf("response status = %d, want %d. Body: %s", resp.StatusCode, status, body)
	}
	return string(body)
}
