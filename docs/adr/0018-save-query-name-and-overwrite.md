# ADR-0018: `--name` で保存クエリに名前を付け、`--save-to <id>` で既存の保存クエリを上書きする

- ステータス: Accepted
- 日付: 2026-12-01
- 関連: [ADR-0017](./0017-save-query-for-human-review.md)（`--save` の保存クエリ）、[ADR-0008](./0008-redash-client-error-classification.md)（エラー分類）、Issue #52

## コンテキスト

ADR-0017 の `--save` には 2 つの不便があった。

- 名前が `sumiq: <ハッシュ>` で固定され、Redash の一覧で何のクエリか分からない
- SQL が 1 文字でも変わると別の保存クエリができる。エージェントと SQL を直しながら詰めると、
  途中の版が溜まり、人間が見たい URL も毎回変わる

ADR-0017 §3 では名前が重複検出のキーを兼ねている。名前を利用者が決められるようにすると、
この関係をどう保つかを決める必要がある。

## 決定

### 1. `--name` は名前を替えるだけで、重複検出の条件は変えない

- `--name` があれば、その名前で作る。`sumiq` タグと draft は ADR-0017 のまま
- 重複検出は ADR-0017 §4 の完全一致（名前・SQL・データソース・`apply_auto_limit`・タグ）のまま、
  名前だけを指定値にする。同じ名前・同じ SQL なら既存を再利用し、名前が違えば別に作る
- `--name` の無いときの名前（`sumiq: <ハッシュ>`）は変えない。ADR-0017 §3 は書き換えない。
  `--name` を付けたときは、名前は「重複検出のキー」ではなく「利用者が付けたラベル」になり、
  SQL を変えれば同じ名前の保存クエリが並ぶ。それを避けたいときに使うのが §2 の `--save-to`
- 空・空白だけ・255 文字超の名前はクエリ実行の前にエラーにする。`Query.name` は
  `db.String(255)` で、PostgreSQL の varchar(255) は文字数で数える

### 2. 上書き先は Redash のクエリ ID で指定する（`--save-to <id>`）

ID は `Saved:` の URL の末尾にそのまま出ている。Redash 側で一意なので照合が要らない。
`--save` を併記してもよいが、要らない。

採らなかった案:

- **独自キー（`--save-key` など）をタグや名前に持たせて上書き先を引く。** 一覧を引いて照合する
  往復が増え、ADR-0017 §4 の 1,000 件の上限に当たると上書きのつもりで新しく作ってしまう。
  人間が画面で名前やタグを書き換えると別のクエリに当たる。ID ならどれも起きない

### 3. 上書きできるのは `sumiq` タグの付いた、アーカイブされていない、同じデータソースのクエリだけ

`GET /api/queries/{id}` で取得し、次のどれかに当たれば書き換えずにエラーにする。

- `sumiq` タグが無い: 人間が手で作ったクエリを、ID の打ち間違いで書き換えないため
- アーカイブ済み: 人間が片付けたものを生き返らせないため
- データソースが `-d` と違う: 可視化やアクセス権が別物になるため、乗り換えない

公開済み（`is_draft: false`）のクエリは上書きを許す。`is_draft` は送らず、出力で
`(公開済み, 上書き)` と分かるようにする。

持ち主は sumiq では確かめない。Redash は持ち主か admin なら書き換えを許す
（`require_object_modify_permission` → `can_modify`）。

### 4. `options` は取得したものに `apply_auto_limit` を重ねて送る

`QueryResource.post` は受け取った値を `setattr` でそのまま入れる（`BaseResource.update_model`）。
`options` の一部だけを送ると、パラメータなど他のキーが消える。

### 5. `data_source_id` を変えずに送る

`QueryResource.post` は `data_source_id` が本文にあるときだけ `require_access(..., not_view_only)` を
確かめる。送らないと閲覧のみのデータソースのクエリも上書きでき、作成（ADR-0017 の支払うコスト）より
緩くなる。

### 6. 衝突は検出しない

前回 sumiq が書いた後に、人間が画面で SQL を編集していても、`--save-to` はそのまま上書きする。
衝突は仕方ないものとして許容する。`version` は送らない。

`QueryResource.post` は本文の `version` が今の `version` と違えば 409 を返す。しかし `Query` は
`version_id_generator: False` で、`QueryResource.post` も `update_model` も `version` を増やさない。
画面の保存も取得した `version` をそのまま送る。人間が編集しても `version` は変わらないので、
送っても 409 にはならない（Redash 自身のテストも `version - 1` を送って 409 を作っている）。

採らなかった案:

- **`version` を送って 409 を扱う。** 上のとおり効かない。効かない仕組みを残すと、守られていると誤解させる
- **取得時の `updated_at` を更新の直前と比べる。** 1 回の実行の中の「取得 → 更新」の間（1 秒未満）しか
  守れない。防ぎたいのは「前回の `--save` から今回の `--save-to` までの間」の編集で、そのためには前回の
  `updated_at` を利用者が受け渡すか、sumiq が手元に状態を持つ必要がある
- **sumiq が書いた SQL のハッシュを description に残し、上書き前に今の SQL と比べる。** 利用者が意識せずに
  画面での編集を検出できるが、description の扱いと上書きを強行するフラグの設計が増える。困った事例が出るまで入れない

### 7. 上書き先の検証も出力の後に行う（Issue #52 の未決事項 1）

ADR-0017 §5 の「保存は出力の後に足すだけのステップ」に揃える。タグ無しや ID 違いでも、
重いクエリを流し終えてから失敗する。失敗しても結果は出力済みで、終了コードは非 0。
ネットワークの要らない検証（`--name` の中身、`--save-to` が 1 以上か）だけは実行前に行う。

### 8. ad-hoc の結果は上書き後の保存クエリにも紐付く（Issue #52 の未決事項 2）

`QueryResource.post` は更新を commit した後に `update_latest_result_by_query_hash()` を呼ぶ。
作成時（`QueryListResource.post`）と同じく、`query_hash` とデータソースが一致する最新の結果が
付く。ソースで確かめた。実機では確かめていない。

## 結果

### 得られるもの

- エージェントと SQL を詰める間、人間が見る URL が 1 つに保たれ、途中の版が溜まらない
- Redash の一覧で、名前から何のクエリか分かる
- 人間が手で作ったクエリを ID の打ち間違いで書き換える事故を、タグの検査で止められる

### 支払うコスト

- **人間が画面で編集した SQL を、`--save-to` が黙って上書きする。** 衝突を検出しないため（§6）
- **admin の API キーでは、他人の `sumiq` タグ付きクエリも上書きできる。** 持ち主を確かめていない
- **上書き先の検証が出力の後なので、ID の打ち間違いでも重いクエリを 1 回流す**
- **`--save-to` 1 回あたり 2 往復（取得と更新）増える**
- **`--name` を付けた保存クエリは、SQL を変えると同じ名前で並ぶ。** `--save-to` を使う前提

## 未決事項

1. **上書き先の持ち主を sumiq 側で確かめるか（Issue #52 の未決事項 3）。** `/api/session` で
   自分の ID を取り、`GET /api/queries/{id}` の `user.id` と照合すれば防げるが、往復が 1 つ増える。
   admin キーを持つエージェントの誤操作が問題になったら別 Issue で入れる
2. **衝突を検出するか。** 人間の編集が消える事故が問題になったら、§6 の description にハッシュを
   残す案を別 Issue で検討する
3. **上書き先の検証を実行前に移すか。** 重いクエリで ID を打ち間違える事故が続くようなら見直す

## 参考

- Redash `redash/handlers/queries.py`（`QueryResource.get` / `QueryResource.post`）:
  https://github.com/getredash/redash/blob/master/redash/handlers/queries.py
- Redash `redash/handlers/base.py`（`BaseResource.update_model`）:
  https://github.com/getredash/redash/blob/master/redash/handlers/base.py
- Redash `redash/models/__init__.py`（`Query.name` / `Query.version` / `__mapper_args__` / `update_latest_result_by_query_hash`）:
  https://github.com/getredash/redash/blob/master/redash/models/__init__.py
- Redash `redash/models/mixins.py`（`get_by_id_and_org`。アーカイブ済みも返す）:
  https://github.com/getredash/redash/blob/master/redash/models/mixins.py
- Redash `redash/permissions.py`（`can_modify` / `require_object_modify_permission` / `require_access`）:
  https://github.com/getredash/redash/blob/master/redash/permissions.py
- Redash `tests/handlers/test_queries.py`（`test_raises_error_in_case_of_conflict`）:
  https://github.com/getredash/redash/blob/master/tests/handlers/test_queries.py
- Redash `client/app/pages/queries/hooks/useUpdateQuery.jsx`（画面の保存も `version` をそのまま送る）:
  https://github.com/getredash/redash/blob/master/client/app/pages/queries/hooks/useUpdateQuery.jsx
- SQLAlchemy「Programmatic or Conditional Version Counters」（`version_id_generator=False`）:
  https://docs.sqlalchemy.org/en/20/orm/versioning.html#programmatic-or-conditional-version-counters
- 確認したコミット: getredash/redash `4b6a2fad4c304960cc3a3c97d38184a86f6335fc`
