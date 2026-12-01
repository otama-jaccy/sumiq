package redash

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeOverwrite は GET / POST /api/queries/{id} だけを受けるモック。
type fakeOverwrite struct {
	t *testing.T
	// get は GET /api/queries/42 の応答。
	get http.HandlerFunc
	// post は POST /api/queries/42 の応答。nil なら postBody をそのまま反映した応答を返す。
	post http.HandlerFunc

	mu       sync.Mutex
	posts    int
	postBody []byte
}

func (f *fakeOverwrite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/queries/42" {
		f.t.Errorf("想定していないリクエスト: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodGet:
		handlerOr(f.t, f.get)(w, r)
	case http.MethodPost:
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.posts++
		f.postBody = body
		f.mu.Unlock()
		if f.post != nil {
			f.post(w, r)
			return
		}
		respond(http.StatusOK, existingQueryJSON(nil))(w, r)
	default:
		f.t.Errorf("想定していないメソッド: %s", r.Method)
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (f *fakeOverwrite) postCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.posts
}

// existingQueryJSON は serialize_query と同じ形の上書き先を組み立てる。mutate で項目を差し替える。
func existingQueryJSON(mutate func(map[string]any)) string {
	q := map[string]any{
		"id": 42, "name": "月次売上", "query": "SELECT 1", "data_source_id": 3,
		"is_draft": true, "is_archived": false, "tags": []string{"sumiq", "sales"}, "version": 7,
		"options": map[string]any{
			"apply_auto_limit": false,
			"parameters":       []any{map[string]any{"name": "from", "type": "date"}},
		},
	}
	if mutate != nil {
		mutate(q)
	}
	b, _ := json.Marshal(q)
	return string(b)
}

func testOverwrite() OverwriteQuery {
	return OverwriteQuery{ID: 42, SQL: "SELECT 2", DataSourceID: 3, Tag: "sumiq", AutoLimit: true}
}

func TestOverwrite_RequestBody(t *testing.T) {
	f := &fakeOverwrite{t: t, get: respond(http.StatusOK, existingQueryJSON(nil))}
	c := start(t, f, nil)

	got, err := c.Overwrite(context.Background(), testOverwrite())
	if err != nil {
		t.Fatalf("Overwrite: %v", err)
	}
	if got.Outcome != Overwritten || !got.IsDraft || !strings.HasSuffix(got.URL, "/queries/42") {
		t.Errorf("Overwrite() = %+v", got)
	}

	var body map[string]any
	if err := json.Unmarshal(f.postBody, &body); err != nil {
		t.Fatalf("更新リクエストの本文が JSON ではありません: %v", err)
	}
	if body["query"] != "SELECT 2" {
		t.Errorf("query = %v", body["query"])
	}
	if body["version"] != float64(7) {
		t.Errorf("取得時の version を送っていません: %v", body["version"])
	}
	if body["data_source_id"] != float64(3) {
		t.Errorf("data_source_id = %v", body["data_source_id"])
	}
	if _, ok := body["name"]; ok {
		t.Errorf("--name 無しなのに name を送っています: %v", body["name"])
	}
	if _, ok := body["is_draft"]; ok {
		t.Errorf("is_draft を送っています（公開済みが draft に戻る）: %v", body["is_draft"])
	}
	opts, _ := body["options"].(map[string]any)
	if opts["apply_auto_limit"] != true {
		t.Errorf("options.apply_auto_limit = %v, want true", opts["apply_auto_limit"])
	}
	if _, ok := opts["parameters"]; !ok {
		t.Errorf("options の他のキーが消えています: %v", opts)
	}
}

func TestOverwrite_WithName(t *testing.T) {
	f := &fakeOverwrite{t: t, get: respond(http.StatusOK, existingQueryJSON(nil))}
	c := start(t, f, nil)

	q := testOverwrite()
	q.Name = "月次売上 v2"
	if _, err := c.Overwrite(context.Background(), q); err != nil {
		t.Fatalf("Overwrite: %v", err)
	}
	var body map[string]any
	_ = json.Unmarshal(f.postBody, &body)
	if body["name"] != "月次売上 v2" {
		t.Errorf("name = %v", body["name"])
	}
}

func TestOverwrite_PublishedStaysPublished(t *testing.T) {
	published := existingQueryJSON(func(q map[string]any) { q["is_draft"] = false })
	f := &fakeOverwrite{t: t, get: respond(http.StatusOK, published), post: respond(http.StatusOK, published)}
	c := start(t, f, nil)

	got, err := c.Overwrite(context.Background(), testOverwrite())
	if err != nil {
		t.Fatalf("Overwrite: %v", err)
	}
	if got.IsDraft || got.Outcome != Overwritten {
		t.Errorf("公開済みを上書きした結果になっていません: %+v", got)
	}
}

func TestOverwrite_NullOptions(t *testing.T) {
	f := &fakeOverwrite{t: t, get: respond(http.StatusOK, existingQueryJSON(func(q map[string]any) { q["options"] = nil }))}
	c := start(t, f, nil)

	if _, err := c.Overwrite(context.Background(), testOverwrite()); err != nil {
		t.Fatalf("Overwrite: %v", err)
	}
	if !strings.Contains(string(f.postBody), `"options":{"apply_auto_limit":true}`) {
		t.Errorf("options = %s", f.postBody)
	}
}

func TestOverwrite_RefusesWithoutWriting(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{"sumiq タグ無し", func(q map[string]any) { q["tags"] = []string{"sales"} }, "タグが付いていない"},
		{"タグが null", func(q map[string]any) { q["tags"] = nil }, "タグが付いていない"},
		{"アーカイブ済み", func(q map[string]any) { q["is_archived"] = true }, "アーカイブ済み"},
		{"データソース違い", func(q map[string]any) { q["data_source_id"] = 4 }, "データソースが違う"},
		{"データソース無し", func(q map[string]any) { q["data_source_id"] = nil }, "データソースが違う"},
		{"version 無し", func(q map[string]any) { delete(q, "version") }, "version"},
		{"ID 違い", func(q map[string]any) { q["id"] = 43 }, "ID が上書き先と違います"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeOverwrite{t: t, get: respond(http.StatusOK, existingQueryJSON(tt.mutate))}
			c := start(t, f, nil)

			_, err := c.Overwrite(context.Background(), testOverwrite())
			if err == nil {
				t.Fatal("書き換えてはいけない保存クエリを上書きしました")
			}
			if !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "42") {
				t.Errorf("ID と理由が分かる文言になっていません: %v", err)
			}
			if n := f.postCount(); n != 0 {
				t.Errorf("更新リクエストを %d 回送りました", n)
			}
		})
	}
}

func TestOverwrite_HTTPErrors(t *testing.T) {
	tests := []struct {
		name     string
		get      http.HandlerFunc
		post     http.HandlerFunc
		wantType string
		status   int
		want     string
	}{
		{"取得が 404", respond(http.StatusNotFound, `{"message":"The requested URL was not found on the server."}`), nil,
			"api", http.StatusNotFound, "保存クエリがありません"},
		{"取得が 403", respond(http.StatusForbidden, `{"message":"forbidden"}`), nil,
			"auth", http.StatusForbidden, "権限がありません"},
		{"更新が 403", respond(http.StatusOK, existingQueryJSON(nil)), respond(http.StatusForbidden, `{"message":"forbidden"}`),
			"auth", http.StatusForbidden, "権限がありません"},
		{"更新が 409", respond(http.StatusOK, existingQueryJSON(nil)), respond(http.StatusConflict, `{"message":"Conflict"}`),
			"api", http.StatusConflict, "上書きしていません"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeOverwrite{t: t, get: tt.get, post: tt.post}
			c := start(t, f, nil)

			_, err := c.Overwrite(context.Background(), testOverwrite())
			var apiErr *APIError
			var authErr *AuthError
			switch tt.wantType {
			case "api":
				if !errors.As(err, &apiErr) || apiErr.StatusCode != tt.status {
					t.Fatalf("APIError(%d) になっていません: %v", tt.status, err)
				}
			case "auth":
				if !errors.As(err, &authErr) || authErr.StatusCode != tt.status {
					t.Fatalf("AuthError(%d) になっていません: %v", tt.status, err)
				}
			}
			if !strings.Contains(err.Error(), "保存クエリ 42 を上書きできませんでした") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("ID と理由が分かる文言になっていません: %v", err)
			}
		})
	}
}

func TestOverwrite_TimeoutIsOverwritePhase(t *testing.T) {
	f := &fakeOverwrite{
		t:    t,
		get:  respond(http.StatusOK, existingQueryJSON(nil)),
		post: func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() },
	}
	c := start(t, f, func(o *Options) { o.Timeout = 200 * time.Millisecond })

	_, err := c.Overwrite(context.Background(), testOverwrite())
	var timeoutErr *TimeoutError
	if !errors.As(err, &timeoutErr) || timeoutErr.Phase != PhaseOverwriteQuery {
		t.Fatalf("上書きの段のタイムアウトになっていません: %v", err)
	}
}

func TestOverwrite_FetchTimeoutSaysNotWritten(t *testing.T) {
	f := &fakeOverwrite{t: t, get: func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }}
	c := start(t, f, func(o *Options) { o.Timeout = 200 * time.Millisecond })

	_, err := c.Overwrite(context.Background(), testOverwrite())
	var timeoutErr *TimeoutError
	if !errors.As(err, &timeoutErr) || timeoutErr.Phase != PhaseFetchQuery {
		t.Fatalf("取得の段のタイムアウトになっていません: %v", err)
	}
	if f.postCount() != 0 {
		t.Error("取得が打ち切られたのに更新しました")
	}
}

func TestOverwrite_RejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*OverwriteQuery)
	}{
		{"ID が 0", func(q *OverwriteQuery) { q.ID = 0 }},
		{"空白だけの名前", func(q *OverwriteQuery) { q.Name = "  " }},
		{"長すぎる名前", func(q *OverwriteQuery) { q.Name = strings.Repeat("あ", MaxQueryNameRunes+1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeOverwrite{t: t}
			c := start(t, f, nil)
			q := testOverwrite()
			tt.mutate(&q)
			if _, err := c.Overwrite(context.Background(), q); err == nil {
				t.Fatal("不正な入力を受け入れました")
			}
		})
	}
}

func TestValidateQueryName(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"通常", "月次売上", false},
		{"上限ちょうど（文字数で数える）", strings.Repeat("あ", MaxQueryNameRunes), false},
		{"上限超え", strings.Repeat("a", MaxQueryNameRunes+1), true},
		{"空", "", true},
		{"空白だけ", " \t\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateQueryName(tt.in); (err != nil) != tt.wantErr {
				t.Errorf("ValidateQueryName(%q) = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
		})
	}
}
