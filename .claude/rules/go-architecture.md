---
paths:
  - "**/*.go"
---

# Go コードの制約

`sumiq` で Go を書くときに必ず守る制約。判断の背景は `docs/adr/` を参照。
1つでも破る変更は書かない・提案しない。破らざるを得ない事情があれば、実装する前に理由を説明して確認を取る。

## レイヤと依存の向き

```
cmd/sumiq/main.go     エントリポイント。依存の組み立てと os.Exit のみ
internal/cli/         コマンド定義。kong を知る唯一の層
internal/app/         ドメインロジック。CLI フレームワークを import しない
internal/config/      設定の読み込み
internal/redash/      Redash API クライアント
internal/mask/        マスクルールの適用
internal/sqlalias/    SQL から結果列の由来になりうる列名を取り出す
```

依存は `cmd → internal/cli → internal/app` の一方向。逆流させない。

`internal/config` と `internal/redash` は `internal/app` から使う外側の部品であり、
**互いを import しない。** 設定のレイヤ構造は Redash の都合と無関係で、
持ち込むと API クライアントを設定ファイル抜きにテストできなくなる。
必要な値は呼び出し側が詰め替えて渡す。

`internal/sqlalias` は**何も import しない葉パッケージ**として保つ。`config` の型を
知らせると、SQL の読み方が設定のレイヤ構造に依存し始める。許可関数は名前の並びだけを渡す。

`internal/mask` は `config` と `redash`、それに `internal/sqlalias` を import する
（ルールの型は `config`、結果の型は `redash`、列の由来は `sqlalias`）。
向きは一方向で、`config` と `redash` は `mask` を知らない。**ここで型を詰め替えない**のは、
変換そのものがルールや列を落としうる経路になるため。落ちたことは出力を見ても分からない。

## 禁止

- **`internal/app` 配下で `github.com/alecthomas/kong` を import すること。**
  ここに kong の型が現れたら境界が壊れたサイン。`internal/cli` 側で詰め替える。

- **`cmd/sumiq/main.go` 以外で `os.Exit` を呼ぶこと。**
  `defer` が実行されず、テストからも呼べない関数になる。「一時的に」も不可。
  他の層はエラーを戻り値で返し、終了コードへの変換は `main` で一度だけ行う。

- **`os.Stdout` / `os.Stderr` への直接書き込み、および `fmt.Print*` の使用。**
  `fmt.Fprint*` に注入済みの `io.Writer` を渡す。

- **パッケージレベルの可変変数（`var` によるグローバル状態）。**
  テスト間で状態が漏れる。フラグの格納先はコマンドごとの構造体に閉じる。

- **`init()` に登録・初期化処理を書くこと。**
  依存の組み立ては `main` で明示的に行う。

- **`pkg/` ディレクトリを作ること。**
  外部モジュールから import させたいものが実際に出るまでは全て `internal/` に置く。

- **`cmd/sumiq/main.go` にロジックを置くこと。**
  依存を組み立て、`internal/cli` を呼び、終了コードを返して終わり。

## 必須

### 出力先は注入する

```go
type Deps struct {
    Out io.Writer
    Err io.Writer
    In  io.Reader
}
```

構造体フィールドか引数で受け取る。テストは `bytes.Buffer` に差し替えて出力内容を検証する。

### kong のコマンドは薄く保つ

コマンドは `internal/cli` にタグ付き構造体 + `Run()` メソッドで定義する。

```go
// internal/cli/root.go
type CLI struct {
    Verbose bool    `help:"詳細ログを出力する"`
    Add     AddCmd  `cmd:"" help:"追加する"`
}

// internal/cli/add.go
type AddCmd struct {
    Name string `arg:"" help:"対象の名前"`
}

func (c *AddCmd) Run(deps *app.Deps) error {
    return app.Add(deps, c.Name)   // 詰め替えるだけ。ロジックを書かない
}
```

**`Run()` にロジックを書かない。** 引数を詰め替えて `internal/app` を呼ぶだけに保つこと。
これがフレームワーク差し替えを可逆にしている唯一の担保であり、この制約群の中で最も壊れやすい。

依存は `kong.Parse()` 後に `ctx.Run(deps)` で注入する。

### kong のタグは書いたら実行して確認する

タグは型のない文字列 DSL で、検証は実行時。`requred` のようなタイポはコンパイルを通り、
`kong.Parse()` で panic する。タグを追加・変更したら必ず一度起動して確認する。

### `Run()` にインタフェース型を注入するなら `Bind` ではなく `BindFor` を使う

`ctx.Run(deps)` で渡した値は具象型（`reflect.TypeOf` の実際の型）をキーに登録される
（kong の `bindings map[reflect.Type]*binding`、`callbacks.go`）。`context.Context` の
ような**インタフェース型**を `Run()` の引数として受け取るコマンドがある場合、
`kong.New(&cli, kong.Bind(ctx))` では `ctx` の具象型（`context.Background()` なら
`context.backgroundCtx` 等）で登録され、`Run(ctx context.Context, ...)` 側が要求する
インタフェース型では引けない。`kong.Parse()` 自体は通り、`ctx.Run()` を呼んだ瞬間に
`couldn't find binding of type context.Context ...` という実行時エラーになる
（`options.go` の `BindFor` のコメントが対処法を示している）。

```go
// 悪い: ctx の具象型でしか引けず、context.Context 引数の Run() では見つからない
parser, _ := kong.New(&cli, kong.Bind(ctx))

// 良い: インタフェース型で明示的に登録する
parser, _ := kong.New(&cli, kong.BindFor(ctx))
```

`internal/cli.Execute` が `context.Context` を注入する経路（#7）で踏んだ。他のインタフェース型
（`io.Writer` 等）を `Run()` の直接の引数にする場合も同じ対処が要る。

### 安全側の検査は「判定できなかった」を「問題なし」に倒さない

マスク・秘密の混入・行数のように、通してしまうと事故になる判定では、
**確認できなかった場合をエラーにする。**

```go
// 悪い: git が落ちた理由を問わず「追跡外」にしてしまう
if errors.As(err, &exitErr) {
    return false, nil
}

// 良い: 「追跡外」を意味する終了コードだけを false にする
if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
    return false, nil
}
return false, fmt.Errorf("判定できませんでした: %w", err)
```

同じ理由で、**検査は「その値が実際に使われるか」と切り離して走らせる。**
負けたレイヤの設定も検査対象にする。「使われないから見なくてよい」は、
最もありふれた構成でだけ検査が消える状態を作る。

### ゼロ値を「未指定」として扱うなら、ゼロ値になる指定を受け付けない

`internal/config` は各フィールドのゼロ値を「未指定」として扱い、マージの
上書き対象から外している。この設計では `timeout: 0s` と書いても下のレイヤの値が
残るため、**利用者から見ると書いた設定が黙って別の値に差し替わる。**

ゼロ値を意味のある値として受け取りたい場合はポインタで受ける（`*bool` の
`auto_limit` がその例）。ポインタにしないなら、ゼロ値の指定を検証で弾く。

### JSON の数値を `any` で受けるなら `UseNumber` を立てる

`encoding/json` の既定では `any` に入る数値がすべて `float64` になる。
`sumiq` が運ぶのは `user_id` のような ID であり、**2^53 を超えた時点で
静かに桁が落ちる。** 出力もマスク後のハッシュも元の値と対応しなくなる。

```go
dec := json.NewDecoder(r)
dec.UseNumber()   // これが無いと 9007199254740993 が 9007199254740992 になる
```

型を決めずに受ける場所（クエリ結果のセル等）では必ず立てる。
立てたことに依存するコメントを書くなら、**どの関数が立てているかを名指しする。**

### Redash の応答で bool に見えるフィールドを `bool` 型でそのまま受けない

Redash のモデルは Python の `bool` を返しているとは限らない。`DataSource.paused`
は `redis_connection.exists(...)` をそのまま返す実装で、redis-py の
`Redis.exists()` は `bool` ではなく `int`（0 または 1）を返す（redis-py の
`commands/core.py` の型注釈）。そのため JSON の応答は `"paused": true/false`
ではなく `"paused": 0/1` という数値になり、Go 側で素朴に `bool` フィールドへ
decode すると `json: cannot unmarshal number into ... of type bool` で落ちる
（`internal/redash/data_sources.go` の `ListDataSources` で実機に対して踏んだ）。

Redash のフィールドが Python のプロパティ実装依存で bool と数値のどちらを
返すか確証が持てない場合は、素朴な `bool` ではなく、両方を読める decode を
用意すること（`DataSource.UnmarshalJSON` / `pausedField` を参照）。
モデル実装（`redash/models/__init__.py` 等）を確認せずに「bool のはず」と
決め打ちしない。

### 外部から来た値を `url.JoinPath` にそのまま渡さない

`url.JoinPath` は要素の中の `/` と `%` をエスケープせず、`..` を辿って詰める。

```go
u.JoinPath("api", "jobs", "../../evil")   // => /evil
u.JoinPath("api", "jobs", "a%2Fb")        // => /api/jobs/a%2Fb → サーバ側で a/b
```

応答から受け取った ID をパス要素にする前に、`/` `%` と `.` `..` を弾く。
自分で組み立てた数値や定数はそのままでよい。

`url.URL` の正規化で `RawPath` を消すのも同じ種類の事故になる。消すと
`EscapedPath` が `Path` を再エンコードし、`%2F` が本物の区切りに変わる。

### リダイレクトを追う前に、認証情報の行き先を確かめる

`http.Client` の既定はリダイレクトを追う。`Authorization` を転送するかの
判定は**ホスト名の比較だけ**で、スキームもポートも見ない
（`shouldCopyHeaderOnRedirect` → `isDomainOrSubdomain`）。
`https://host` から `http://host` へのリダイレクトで、秘密が平文で流れる。

加えて Go は 301 / 302 / 303 で POST を GET に落とす。追う必要が無いなら
`CheckRedirect` で拒否する。

`CheckRedirect` が返したエラーは `*url.Error` に包まれ、その URL フィールドに
**リダイレクト先がクエリごと**入る。文言側で URL を伏せても包みから出るため、
専用の型を返して呼び出し側で包みを捨てる。

### 列名の照合に `path.Match` / `filepath.Match` を使わない

どちらも `/` を区切りとして扱い、`*` と `?` が `/` をまたがない。加えて `\` を
打ち消しとして読む。

```go
path.Match("*", "payload/user/email")        // => false
path.Match(`payload\user`, `payload\user`)   // => false（\u が u に化ける）
```

列名は `sumiq` が決めるものではなく、`SELECT ... AS "payload/user/email"` と
書けばどうにでもなる。**`patterns: ["*"]` が列にマッチしない状態は、マスクが
黙って外れることを意味する。** `filepath.Match` は Windows で `\` の扱いが変わり、
同じ設定が実行環境で違う結果になる。

パターンは正規表現に直して照合する（[ADR-0010](../../docs/adr/0010-mask-pattern-dialect.md)）。

同じ理由で、**照合器を組み立てられないパターンはエラーにする。**「何にもマッチしない
パターン」として読み飛ばすと、そのルールが消えたまま実行される。

### 列名の由来（別名）を辿る検査は、辿れなかったことを「由来なし」に倒さない

マスクは結果の**列名**にしか照合されない。列名はクエリの書き方で決まるため、
`SELECT email AS contact` と書くだけでルールが外れる。`internal/sqlalias` が
SQL から由来を取り出し、`internal/mask` がその由来にもルールを照合して
最も強いものを適用する（[ADR-0016](../../docs/adr/0016-sql-alias-mask-propagation.md)）。

この経路には、壊しやすく壊れても出力に何も現れない箇所がいくつかある。

**解析結果を省略できる形にしない。** `Engine.Apply` は
`*sqlalias.Analysis` を必須の引数で受け取る。別メソッド・オプション引数・
`nil` を空の解析として扱う実装のいずれも、渡し忘れが実行時にしか分からず、
別名で改名された列のマスクが黙って外れる。渡し忘れはコンパイルエラーにする。

```go
// 悪い: 呼び忘れても通る。別名の列のマスクが外れたことは出力に現れない
func (e *Engine) Apply(res *redash.Result) (*redash.Result, Summary, error)
func (e *Engine) ApplyWithAlias(res *redash.Result, a *sqlalias.Analysis) (...)

// 良い: 渡さなければコンパイルできない
func (e *Engine) Apply(res *redash.Result, a *sqlalias.Analysis) (*redash.Result, Summary, error)
```

**`internal/sqlalias` の型を詰め替えない。** `map[string][]string` に移し替えると
その変換が由来を落としうる経路になる。`internal/mask` は
`sqlalias.Origin` / `sqlalias.Exemption` をそのまま持ち回り、
`internal/output` までその型で運ぶ（`internal/config` と `internal/redash` の
型を詰め替えないのと同じ理由）。

**判定不能をどう扱うかの決定は `internal/mask` に1つだけ置く。** `alias_guard` を
`internal/app` でも読んで判定すると、利用者から見て同じ状況なのに、どちらの
検査が先に効いたかで文言が変わり、片方だけ直したときに挙動がずれる。
`internal/app` は `Engine.PrecheckAlias`（ネットワークに出る前）と
`Summary.AliasUndetermined`（実行後の警告）を使うだけにする。

**キーワード表に「列名になりうる語」を載せない。** `internal/sqlalias` は式に
現れた識別子を由来として拾い、キーワード表に載せた語を除く。載せ忘れた語は
列名として拾われ**過剰にマスクする側**（安全側）に倒れるが、`date` / `text` の
ように列名と綴りが同じ語を載せると**伝播が落ちる**。型名は載せない。
`CAST(email AS varchar)` の `varchar` を列名として拾う過剰さの方が安全。

**キーワードを目印にするなら、それが区切りにも使われないかを確かめる。** `FROM` は
句の始まりでもあり、`extract(year FROM ts)` / `trim(both ' ' FROM s)` /
`substring(s FROM 1)` では引数の区切りでもある。「`FROM` の直後は列名ではない」と
決めると、区切りの後ろにある**本物の列名を落とす**。過剰に拾う側の間違いは
過剰マスクで済むが、この向きの間違いはマスクが外れる。括弧を開いたのが関数呼び出しか
どうかで区別する（`internal/sqlalias.isCallOpen`）。

**方言で読み方が変わる書き方は、片方に倒さずエラーにする。** 文字列リテラルの
中のバックスラッシュ（MySQL / BigQuery は打ち消し、PostgreSQL の
`standard_conforming_strings` は打ち消さない）のように、終端位置が方言で
変わる並びは、読めたことにすると以降の `AS` やカンマの位置がずれた別名マップが
できる。ずれた結果は「マスクが1つ外れた」という形でしか現れない。
判定不能として返し、`alias_guard` の判断に委ねる。

### 値の一部を残す処理は「残す条件」として書く

マスクで値の一部を残すとき、条件を満たさない入力は**全て伏せる側に倒す。**
残す量を入力に合わせて調整しない。

```go
// 悪い: 残す指定が値より長いと、値がそのまま出る
if prefix < len(rs) { ... }
return s

// 良い: 残せないなら全部伏せる
if prefix >= len(rs) || suffix >= len(rs) || prefix+suffix >= len(rs) {
    return redacted
}
```

`prefix + suffix` だけを見ると、極端な値で桁溢れして負になり検査をすり抜ける。
片方ずつ先に比べること。

### 外部コマンドを起動するなら `WaitDelay` を設定する

`exec.CommandContext` が kill するのは直接の子だけである。孫が標準出力の
パイプを握ったままだと `Output()` は EOF を待って止まり続け、
**タイムアウトを設定しても効かない。**

```go
cmd := exec.CommandContext(ctx, name, args...)
cmd.WaitDelay = 5 * time.Second   // これが無いと締切は守られない
```

### `text/tabwriter` に渡すセルは制御文字をエスケープする

`text/tabwriter` は `\t` `\v` をセルの区切り、`\n` `\f` を行の区切りとして
構造的に解釈する（パッケージのドキュメントコメントより）。自由記述の列の値に
これらの文字が含まれると、値の一部が列・行の境界と誤読され、以降のセルが
隣の行や列にずれて出力が壊れる。切り詰めではなく、`strings.NewReplacer` で
バックスラッシュ付きの可視表記（`\t` を書き起こした `\` + `t` の2文字、等）に
置き換えてから渡すこと（[ADR-0004](../../docs/adr/0004-output-formats.md)、
`internal/output`）。

同じ理由で、tabwriter のセルに ANSI エスケープシーケンスで色を付けない。
tabwriter は全 Unicode コードポイントを同じ幅として列幅を計算するため、
不可視のエスケープバイトもそのままセル幅に数えられ、列がずれる。TTY 向けの
装飾は `tabwriter.Debug`（列の境界に `|` を挿む標準ライブラリの機能）のように
セルの中身を変えない形で行う。

### `redash.Client` に単発 GET のメソッドを足すなら、timeout の打ち切りを `classifyContextErr` に通す

`internal/redash` の `do` は `context.WithTimeout` の締切超過を、通信そのものの
失敗と区別せず `connectError` に包んで返す（実装のコメント参照）。`Execute` は
締切超過を `classifyContextErr` に通し、呼び出し側のキャンセルと区別したうえで
`*TimeoutError` に変換している。これを素通しすると、実際にはタイムアウトなのに
「Redash への接続に失敗しました」という誤った文言になる（`ListDataSources` で
一度踏んだ。[ADR-0014](../../docs/adr/0014-non-masked-output-formatters.md) の
実装時に `/code-review` で検出）。

```go
// 悪い: do の締切超過エラーをそのまま返す
func (c *Client) ListDataSources(ctx context.Context) ([]DataSource, error) {
	execCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var ds []DataSource
	if err := c.do(execCtx, http.MethodGet, c.resolve("api", "data_sources"), nil, &ds); err != nil {
		return nil, err // connectError のまま。締切超過も「接続失敗」と表示される
	}
	return ds, nil
}

// 良い: classifyContextErr で締切超過を *TimeoutError に変換する
func (c *Client) ListDataSources(ctx context.Context) ([]DataSource, error) {
	execCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var ds []DataSource
	if err := c.do(execCtx, http.MethodGet, c.resolve("api", "data_sources"), nil, &ds); err != nil {
		return nil, c.classifyContextErr(ctx, execCtx, PhaseListDataSources, "", err)
	}
	return ds, nil
}
```

3段構え（submit/wait/fetch）以外の単発 GET を足す場合も、専用の `Phase` を
`errors.go` に追加し、`TimeoutError.Error()` にその段に合った文言を足すこと。

`classifyContextErr` は締切超過・キャンセルのエラーを**丸ごと置き換える。** 先に
`fmt.Errorf("... %s ...: %w", url, err)` で文脈を足してから通すと、足した文脈ごと
`TimeoutError` に差し替わって消える。作成 → 更新のように前段の成果（作成済みクエリの
URL 等）を伝えたい複数段の処理では、**分類してから**文脈を足す（`Client.Save` の
`PhaseMarkDraft`。#47 の `/code-review` で検出）。

### 既存スライスを切り詰めて返すなら、3つ目のインデックスで cap を切る

`s[:n]` は capacity を元のスライスから引き継ぐ。戻り値に別の要素を append すると、
capacity の範囲内では新しい配列を確保せず元の配列に書き込むため、**呼び出し元が
append しただけで、切り詰める前の入力側の値まで書き換わる。**

```go
// 悪い: out が append されると、cap の範囲で src の続きを踏む
out := src[:n]

// 良い: 3つ目のインデックスで cap を len に固定し、配列を分離する
out := src[:n:n]
```

`max_rows` の truncate（`internal/rowguard`）のように、安全装置として入力の
一部だけを新しい意味の値にして返す関数で踏みやすい。

### `json.Decoder` でストリーミング読みするなら、キーの到達順に処理ロジックを依存させない

JSON オブジェクトのキー順は仕様として保証されない。`encoding/json` を
`Decoder.Token` で手動走査するとき、「このキーは先に来るはず」という前提で
組むと、送信側の実装が変わる・別のシリアライザを経由する・プロキシが
並べ替える、のいずれかでキー順が変わった応答を誤って壊れているとみなす。

```go
// 悪い: rows が columns より先に来る前提で、上限に達した時点で
// 読むのをやめて接続を切る。columns がまだ来ていなければ、
// 「columns がありません」と誤って落ちる。
```

一方のキーを先に処理し終える必要がある値（列名で行を射影する等）は、
両方のキーを最後まで読み切ってから組み立てる。読み捨ててよい値は
`any` ではなく `json.RawMessage` で受ける。ネストした map・slice・
interface へ組み立てる分の割り当てを払わずに済む
（[ADR-0013](../../docs/adr/0013-bounded-fetch.md)）。

## テスト

- `internal/app` は kong に依存しないので、素の関数としてテーブルドリブンで検証する。
  外部プロセスを起動する E2E は書かない。
- 出力の検証は `bytes.Buffer` で行う。ゴールデンファイルが必要になったら相談する。

### プロセスの状態はテストから差し替えられる形で受け取る

カレントディレクトリ・環境変数・ホームディレクトリ・外部コマンドの有無に
依存するコードは、それらを引数か構造体のフィールドで受け取る。
`os.Setenv` や `os.Chdir` で書き換えるテストは状態が漏れる。

環境変数はスライス（`os.Environ()` 形式）で受け取り、`nil` のときだけ
プロセスの環境に落ちる形にする。テストは空スライスを渡す。
**`nil` と空スライスを同じ扱いにしない。** 同じにすると、実行環境に変数が
あるかどうかでテストの結果が変わる。

### 応答を止めるテストサーバは、締切と競争させない

`httptest` のハンドラを止めて打ち切りを再現するとき、2つ踏みやすい。

**`t.Cleanup` は後入れ先出しで走る。** `srv.Close()` は実行中のハンドラの
終了を待つため、ハンドラを解放する `close(ch)` を先に登録すると、
`Close()` が待ち、ハンドラは `ch` を待って**テストごと止まる。**

```go
srv := httptest.NewServer(h)
t.Cleanup(srv.Close)              // 先に登録 = 後に走る
t.Cleanup(func() { close(ch) })   // 後に登録 = 先に走る
```

**どの段で締切が切れるかを壁時計に賭けない。** 前の段が実行環境の負荷で
遅れると、狙っていない段で打ち切られて別の理由で落ちる。止めたい段だけを
無限に待たせ、締切はそこでしか切れない長さにする。到達したことは
チャネルで確認する。

### 安全側の検査には、壊して落ちることを確かめたテストを置く

「弱化を防ぐ」種類の検査は、実装を1行変えれば黙って無効化できる。
検査を追加したら、**その検査を外すと落ちるテストがあることを確認する。**
通っていることの確認だけでは、検査が効いているかは分からない。

## 構成の育て方

最初から全ディレクトリを切らない。サブコマンドが増えるまで `internal/cli` 内はフラットでよい。
ただし上記の禁止・必須は規模に関係なく最初から適用する。

## ADR

- [ADR-0001](../../docs/adr/0001-layered-cli-architecture.md): レイヤ構成
- [ADR-0002](../../docs/adr/0002-adopt-kong-as-cli-framework.md): CLI フレームワークに kong を採用
- [ADR-0007](../../docs/adr/0007-layered-merge-guards.md): レイヤードマージの安全ガード
  （上の「安全側の検査」「ゼロ値」「`WaitDelay`」の背景）
- [ADR-0008](../../docs/adr/0008-redash-client-error-classification.md): Redash クライアントの
  エラー分類と応答の読み方（上の「`UseNumber`」「`url.JoinPath`」「リダイレクト」の背景）
- [ADR-0009](../../docs/adr/0009-mask-null-strength.md): マスク方法 `null` の強度
- [ADR-0010](../../docs/adr/0010-mask-pattern-dialect.md): 列名パターンの方言
  （上の「`path.Match` を使わない」の背景）
- [ADR-0011](../../docs/adr/0011-partial-keep-options.md): `partial` の `keep` の仕様
  （上の「残す条件として書く」の背景）
- [ADR-0012](../../docs/adr/0012-poll-transient-retry.md): ポーリング中の一時的な失敗（接続失敗・429・5xx）のリトライ方針
- [ADR-0013](../../docs/adr/0013-bounded-fetch.md): fetch の取得を打ち切り可能にする
  （上の「`json.Decoder` でストリーミング読みするなら」の背景）
- [ADR-0014](../../docs/adr/0014-non-masked-output-formatters.md): マスク不要なコマンドは
  `Render` を経由しない独立した formatter を持つ（上の「単発 GET の `classifyContextErr`」の背景）
- [ADR-0016](../../docs/adr/0016-sql-alias-mask-propagation.md): 別名（AS）で改名された列に
  マスクを伝播する（上の「列名の由来（別名）を辿る検査」の背景）
- [ADR-0017](../../docs/adr/0017-save-query-for-human-review.md): `--save` で draft の保存クエリを作り、
  人間が生の結果を Redash の画面で見られるようにする
- [ADR-0018](../../docs/adr/0018-save-query-name-and-overwrite.md): `--name` で保存クエリに名前を付け、
  `--save-to <id>` で既存の保存クエリを上書きする

設計判断を変える場合は既存 ADR を書き換えず、ステータスを `Superseded by ADR-XXXX` にして新しい ADR を立てる。

以下に該当したら ADR-0002（kong 採用）の再検討を提案すること。

- 社外配布が決まり shell 補完が要件になった
- man ページ生成が必要になった
- フラグ / コマンドの動的生成が必要になった
