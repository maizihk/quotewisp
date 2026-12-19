package admin_test

import (
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"sentence-api/internal/web/store"
)

func TestSentenceCreateWithDisabledCategory(t *testing.T) {
	env := setupEnv(t)
	ctx := t.Context()
	if err := env.store.CreateCategory(ctx, "replacement", "可用分类", 0); err != nil {
		t.Fatal(err)
	}
	env.login(t)

	page := categoryFormBody(t, env.do(t, http.MethodGet, "/admin/sentences/new", nil, nil), http.StatusOK)
	options := categoryFormOptions(t, page)
	if !strings.HasPrefix(options, `<option value="" selected disabled>请选择分类</option>`) ||
		!strings.Contains(options, `<option value="original">`) ||
		strings.Count(options, " selected") != 1 {
		t.Fatalf("new form must require an explicit category selection: %s", options)
	}
	fields := url.Values{
		"csrf_token": {csrfFromPage(t, page)},
		"content":    {"后台新增句子"},
		"category":   {"original"},
		"source":     {"出处"},
		"author":     {"作者"},
	}
	if err := env.store.SetCategoryEnabled(ctx, "original", false, 0); err != nil {
		t.Fatal(err)
	}

	const createPath = "/admin/sentences"
	page = categoryFormBody(t, env.do(t, http.MethodPost, createPath, fields, nil), http.StatusBadRequest)
	assertUnavailableCategoryOptions(t, categoryFormOptions(t, page))

	fields.Set("csrf_token", csrfFromPage(t, page))
	fields.Del("category") // A request that bypasses browser validation omits the disabled placeholder.
	categoryFormBody(t, env.do(t, http.MethodPost, createPath, fields, nil), http.StatusNotFound)

	fields.Set("category", "replacement")
	fields.Set("author", strings.Repeat("字", 129))
	page = categoryFormBody(t, env.do(t, http.MethodPost, createPath, fields, nil), http.StatusBadRequest)
	options = categoryFormOptions(t, page)
	if !strings.Contains(options, `<option value="replacement" selected>`) || strings.Count(options, " selected") != 1 {
		t.Fatalf("an enabled selection must survive a field validation error: %s", options)
	}
	var count int
	if err := env.store.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM sentences").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid create attempts inserted %d sentences", count)
	}

	fields.Set("csrf_token", csrfFromPage(t, page))
	fields.Set("author", "作者")
	resp := env.do(t, http.MethodPost, createPath, fields, nil)
	categoryFormBody(t, resp, http.StatusSeeOther)
	uuid, ok := strings.CutPrefix(resp.Header.Get("Location"), createPath+"/")
	if !ok || uuid == "" {
		t.Fatalf("create redirect must point to the new sentence: %q", resp.Header.Get("Location"))
	}
	item, err := env.store.GetSentence(ctx, uuid)
	if err != nil {
		t.Fatal(err)
	}
	if item.CategoryCode != "replacement" || item.Content != fields.Get("content") {
		t.Fatalf("created sentence = %+v, want the submitted content in replacement", item)
	}
}

func TestDisabledCategoryDetailForms(t *testing.T) {
	env := setupEnv(t)
	ctx := t.Context()
	if err := env.store.CreateCategory(ctx, "replacement", "可用分类", 0); err != nil {
		t.Fatal(err)
	}
	uuid, err := env.store.CreateSentence(ctx, store.SentenceFields{
		Content: "停用分类下的句子", CategoryCode: "original", Source: "出处", Author: "作者",
	})
	if err != nil {
		t.Fatal(err)
	}
	submissionID, err := env.store.CreateSubmission(ctx, store.NewSubmission{
		Content: "停用分类下的投稿", CategoryCode: "original", Source: "出处", Author: "作者",
		Contact: "c@example.com", ClientIP: netip.MustParseAddr("203.0.113.1"),
	}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	env.login(t)

	sentencePath := "/admin/sentences/" + uuid
	submissionPath := "/admin/submissions/" + u64(submissionID)
	forms := []struct {
		name, detailPath, postPath, content string
	}{
		{"sentence", sentencePath, sentencePath, "停用分类下的句子"},
		{"submission", submissionPath, submissionPath + "/approve", "停用分类下的投稿"},
	}
	for _, form := range forms {
		t.Run(form.name+"/enabled", func(t *testing.T) {
			page := categoryFormBody(t, env.do(t, http.MethodGet, form.detailPath, nil, nil), http.StatusOK)
			options := categoryFormOptions(t, page)
			if !strings.Contains(options, `<option value="original" selected>`) || strings.Count(options, " selected") != 1 {
				t.Fatalf("current enabled category must be the only selected option: %s", options)
			}
		})
	}

	if err := env.store.SetCategoryEnabled(ctx, "original", false, 1); err != nil {
		t.Fatal(err)
	}
	for _, form := range forms {
		t.Run(form.name+"/disabled", func(t *testing.T) {
			page := categoryFormBody(t, env.do(t, http.MethodGet, form.detailPath, nil, nil), http.StatusOK)
			assertUnavailableCategoryOptions(t, categoryFormOptions(t, page))

			fields := url.Values{
				"csrf_token": {csrfFromPage(t, page)},
				"content":    {form.content},
				"category":   {"original"},
				"source":     {"出处"},
				"author":     {"作者"},
			}
			// A tab opened before the category was disabled can still submit its old selection.
			page = categoryFormBody(t, env.do(t, http.MethodPost, form.postPath, fields, nil), http.StatusBadRequest)
			assertUnavailableCategoryOptions(t, categoryFormOptions(t, page))

			fields.Set("category", "replacement")
			fields.Set("author", strings.Repeat("字", 129))
			page = categoryFormBody(t, env.do(t, http.MethodPost, form.postPath, fields, nil), http.StatusBadRequest)
			options := categoryFormOptions(t, page)
			if !strings.Contains(options, `<option value="replacement" selected>`) || strings.Count(options, " selected") != 1 {
				t.Fatalf("an enabled selection must survive a field validation error: %s", options)
			}
		})
	}
}

func categoryFormBody(t *testing.T, resp *http.Response, status int) string {
	t.Helper()
	defer resp.Body.Close()
	body := readBody(resp)
	if resp.StatusCode != status {
		t.Fatalf("status = %d, want %d: %s", resp.StatusCode, status, body)
	}
	return body
}

func categoryFormOptions(t *testing.T, page string) string {
	t.Helper()
	_, afterSelect, foundSelect := strings.Cut(page, `<select name="category" required>`)
	options, _, foundEnd := strings.Cut(afterSelect, `</select>`)
	if !foundSelect || !foundEnd {
		t.Fatal("missing required category select")
	}
	return strings.TrimSpace(options)
}

func assertUnavailableCategoryOptions(t *testing.T, options string) {
	t.Helper()
	if !strings.HasPrefix(options, `<option value="" selected disabled>`) ||
		!strings.Contains(options, `请选择启用分类`) ||
		!strings.Contains(options, `<option value="replacement">`) ||
		strings.Contains(options, `<option value="original"`) ||
		strings.Count(options, " selected") != 1 {
		t.Fatalf("the empty placeholder must be selected with only enabled categories available: %s", options)
	}
}
