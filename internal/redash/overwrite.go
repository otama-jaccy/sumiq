package redash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxQueryNameRunes は保存クエリの名前の長さの上限。
// Query.name は db.String(255)（redash/models/__init__.py）で、PostgreSQL の
// varchar(255) はバイトではなく文字数で数える。
const MaxQueryNameRunes = 255

// ValidateQueryName は保存クエリの名前として Redash に送れるかを確かめる。
func ValidateQueryName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("保存クエリの名前が空です")
	}
	if n := utf8.RuneCountInString(name); n > MaxQueryNameRunes {
		return fmt.Errorf("保存クエリの名前が長すぎます（%d 文字。上限は %d 文字）", n, MaxQueryNameRunes)
	}
	return nil
}

// OverwriteQuery は既存の保存クエリを上書きする入力。
type OverwriteQuery struct {
	// ID は上書き先の Redash のクエリ ID。
	ID int64
	// Name は新しい名前。空なら名前は変えない。
	Name string
	// SQL は新しいクエリ本文。
	SQL string
	// DataSourceID は ad-hoc 実行に使った data_source_id。上書き先と一致しなければ書き換えない。
	DataSourceID int
	// Tag は上書きを許す目印のタグ。付いていない保存クエリは書き換えない。
	Tag string
	// AutoLimit は ad-hoc 実行に渡した apply_auto_limit。
	AutoLimit bool
}

// fetchedQuery は GET /api/queries/{id} の応答のうち、上書きの判断と本文の組み立てに使うもの。
//
// options は丸ごと受けて送り返す。POST /api/queries/{id} は setattr で
// options を置き換えるため（redash/handlers/base.py の update_model）、
// 一部だけ送るとパラメータ等の他のキーが消える。
type fetchedQuery struct {
	ID           int64                      `json:"id"`
	DataSourceID *int                       `json:"data_source_id"`
	IsArchived   bool                       `json:"is_archived"`
	Tags         []string                   `json:"tags"`
	Version      *int                       `json:"version"`
	Options      map[string]json.RawMessage `json:"options"`
}

// Overwrite は q.ID の保存クエリの SQL と apply_auto_limit を書き換える。
//
// sumiq タグが無い・アーカイブ済み・データソースが違う保存クエリは書き換えない。
// is_draft は送らないので、公開済みのクエリは公開済みのまま残る。
func (c *Client) Overwrite(ctx context.Context, q OverwriteQuery) (*SavedQuery, error) {
	if q.ID <= 0 {
		return nil, fmt.Errorf("上書き先のクエリ ID は 1 以上で指定してください: %d", q.ID)
	}
	if q.Name != "" {
		if err := ValidateQueryName(q.Name); err != nil {
			return nil, err
		}
	}
	if q.Tag == "" {
		return nil, errors.New("保存クエリのタグは必須です")
	}
	if q.DataSourceID <= 0 {
		return nil, fmt.Errorf("data_source_id は 1 以上で指定してください: %d", q.DataSourceID)
	}

	execCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	saved, err := c.overwrite(execCtx, q)
	if err != nil {
		err = c.classifyContextErr(ctx, execCtx, PhaseOverwriteQuery, "", err)
		return nil, fmt.Errorf("保存クエリ %d を上書きできませんでした: %w", q.ID, explainOverwriteErr(err))
	}
	return saved, nil
}

func (c *Client) overwrite(ctx context.Context, q OverwriteQuery) (*SavedQuery, error) {
	target := c.resolve("api", "queries", strconv.FormatInt(q.ID, 10))

	var cur fetchedQuery
	if err := c.do(ctx, http.MethodGet, target, nil, &cur); err != nil {
		return nil, err
	}
	if err := checkOverwritable(&cur, q); err != nil {
		return nil, err
	}

	options := make(map[string]json.RawMessage, len(cur.Options)+1)
	for k, v := range cur.Options {
		options[k] = v
	}
	options["apply_auto_limit"] = json.RawMessage(strconv.FormatBool(q.AutoLimit))

	body, err := json.Marshal(struct {
		Name    string                     `json:"name,omitempty"`
		Query   string                     `json:"query"`
		Options map[string]json.RawMessage `json:"options"`
		// data_source_id は変えないが送る。送ったときだけ QueryResource.post が
		// require_access(not_view_only) を確かめ、作成時と同じ権限が要るようになる。
		DataSourceID int `json:"data_source_id"`
		Version      int `json:"version"`
	}{
		Name:         q.Name,
		Query:        q.SQL,
		Options:      options,
		DataSourceID: q.DataSourceID,
		Version:      *cur.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("リクエストを組み立てられませんでした: %w", err)
	}

	var updated savedQuery
	if err := c.do(ctx, http.MethodPost, target, body, &updated); err != nil {
		return nil, err
	}
	if updated.ID != q.ID {
		return nil, fmt.Errorf("Redash の応答のクエリ ID が上書き先と違います: %d", updated.ID)
	}
	saved, err := c.toSavedQuery(&updated, false)
	if err != nil {
		return nil, err
	}
	saved.Overwritten = true
	return saved, nil
}

// checkOverwritable は上書き先を書き換えてよいかを確かめる。
func checkOverwritable(cur *fetchedQuery, q OverwriteQuery) error {
	if cur.ID != q.ID {
		return fmt.Errorf("Redash の応答のクエリ ID が上書き先と違います: %d", cur.ID)
	}
	if !slices.Contains(cur.Tags, q.Tag) {
		return fmt.Errorf("%q タグが付いていないため書き換えません。sumiq が作った保存クエリだけを上書きできます", q.Tag)
	}
	if cur.IsArchived {
		return errors.New("アーカイブ済みのため書き換えません")
	}
	if cur.DataSourceID == nil || *cur.DataSourceID != q.DataSourceID {
		got := "なし"
		if cur.DataSourceID != nil {
			got = strconv.Itoa(*cur.DataSourceID)
		}
		return fmt.Errorf("データソースが違うため書き換えません（保存クエリは %s、-d は %d）", got, q.DataSourceID)
	}
	// version を送らないと QueryResource.post は衝突を検出せずに上書きする。
	if cur.Version == nil {
		return errors.New("Redash の応答に version が無く、衝突を検出できないため書き換えません")
	}
	return nil
}

// explainOverwriteErr は 404 / 403 / 409 に理由を添える。型は %w で残す。
func explainOverwriteErr(err error) error {
	var apiErr *APIError
	var authErr *AuthError
	switch {
	case errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound:
		return fmt.Errorf("その ID の保存クエリがありません: %w", err)
	case errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict:
		return fmt.Errorf("取得してから更新するまでの間に、保存クエリが他で更新されました。上書きしていません: %w", err)
	case errors.As(err, &authErr) && authErr.StatusCode == http.StatusForbidden:
		return fmt.Errorf("書き換える権限がありません。持ち主か admin で、データソースに書き込める必要があります: %w", err)
	default:
		return err
	}
}
