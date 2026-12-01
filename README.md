# sumiq

A CLI that runs ad-hoc queries against Redash and prints the results through
a masking policy you define.

Instead of dumping raw SQL results straight to a screen or a CI log, `sumiq`
passes them through a masking policy (`sumiq.yaml`) that your team reviews
ahead of time. That policy lives in git, so it's reviewable like any other
code change.

**`sumiq` is not a security boundary.** Anyone with the underlying Redash API
key can bypass it entirely by calling the API directly. Its purpose is
accident prevention and making the masking policy reviewable — not access
control.

## Features

- Runs a query against a named Redash data source and prints masked results
- Masking rules are declared in a config file, reviewed in git, and applied
  consistently across every invocation
- Layered config (shared + local + env + flags) so personal setup never
  weakens a team's reviewed masking policy
- `table` / `json` / `csv` output, with masking/truncation info reported
  separately on stderr so stdout stays pipeable
- A real row cap (`max_rows`) that's enforced client-side, so it still
  applies even when Redash's own query-level limit doesn't

## Installation

```bash
go install github.com/otama-jaccy/sumiq/cmd/sumiq@latest
```

To pin a specific release, replace `@latest` with a tag from
[Releases](https://github.com/otama-jaccy/sumiq/releases):

```bash
go install github.com/otama-jaccy/sumiq/cmd/sumiq@v0.1.0
```

Or clone and build it yourself:

```bash
git clone https://github.com/otama-jaccy/sumiq.git
cd sumiq
go build -o sumiq ./cmd/sumiq
```

## Quick start

1. Set up config files (see [Configuration](#configuration) below):

   ```bash
   sumiq init
   ```

   This creates `sumiq.yaml` and `sumiq.local.yaml` in the current directory
   (see [`sumiq init`](#sumiq-init) below for details). Alternatively, copy
   the two example files by hand:

   ```bash
   cp sumiq.yaml.example sumiq.yaml
   cp sumiq.local.yaml.example sumiq.local.yaml
   ```

2. Provide your Redash API key (see [API key](#api-key) below; the fastest
   way is an environment variable):

   ```bash
   export SUMIQ_REDASH_API_KEY=xxxxxxxx
   ```

3. Run a query:

   ```bash
   sumiq query -d analytics "SELECT id, email FROM users LIMIT 10"
   ```

   - `-d` / `--data-source` is required. It only accepts a name defined in
     your config — you can't pass a numeric data source ID directly, and
     there is no default.
   - `--format` selects `table` (default), `json`, or `csv`.

   ```bash
   sumiq query -d analytics --format json "SELECT id, email, memo FROM users" | jq .
   ```

Masking and truncation info is printed to stderr. stdout carries only the
data, so it stays safe to pipe:

```
Masked: email (partial), memo (redact)
Dropped: --
Rows: 342
```

## Configuration

The sections below cover the parts that are easy to get wrong. For the
complete schema — every key, its type, its default, and the rules that govern
it — see **[Configuration file reference](docs/configuration.md)**.

Config is resolved by layering multiple files together (later layers win;
scalars are overridden, not merged):

```
1. built-in defaults
2. ~/.config/sumiq/config.yaml   user-wide
3. <repo>/sumiq.yaml             shared, committed to the repo
4. <repo>/sumiq.local.yaml       local, gitignored
5. SUMIQ_* environment variables
6. command-line flags
```

Layers 3 and 4 are searched by walking up from the current directory to the
git repository root, and **every file found is layered in** — not just the
closest one. In a monorepo with `sumiq.yaml` at both the repo root and
`packages/etl/`, both are loaded and their masking rules are unioned.
Passing `--config` explicitly skips this search (layers 2–4) entirely.

Run `sumiq init`, or copy the two example files by hand, to get started (see
[Quick start](#quick-start)):

- **`sumiq.yaml`** (shared config) — your Redash endpoint, data source
  definitions, and masking rules. Committed to git and reviewed by your team.
- **`sumiq.local.yaml`** (local config) — your API key, plus any personal
  data sources or extra masking rules that only apply on your own machine.

### `sumiq init`

```bash
sumiq init
sumiq init --force
```

Creates `sumiq.yaml` and `sumiq.local.yaml` in the **current directory**
(there's no option to target a different directory). Both files are always
created together — you can't generate just one.

- If either file already exists, `sumiq init` refuses to run and neither file
  is written (no partial overwrite). The error names the file(s) in conflict.
- `--force` overwrites both files. There's no per-file overwrite flag.
- On success, next steps (setting up the API key, editing `sumiq.yaml`) are
  printed to stderr, keeping stdout free for piping elsewhere.
- If the current directory's `.gitignore` doesn't have a `sumiq.local.yaml`
  entry, a warning is printed to stderr. **`sumiq init` never edits
  `.gitignore` itself** — add the line by hand.

### Add `sumiq.local.yaml` to `.gitignore`

**Required.** This repo's own `.gitignore` already lists `sumiq.local.yaml`
(without a leading `/`, so that local configs placed in subdirectories are
also excluded — see the search behavior above). If you're reusing this setup
in a fork or a different repo, add the same line to your own `.gitignore`.

### API key

Writing `redash.api_key` / `redash.api_key_command` into a file **tracked by
git** (typically `sumiq.yaml`) makes `sumiq` refuse to start at load time.
This isn't a "please don't do this" convention — it's enforced structurally.

**That check works by asking `git ls-files` whether the file is tracked, so
a brand-new file you haven't `git add`ed yet is not covered.** Creating a
fresh `sumiq.yaml` and writing an API key into it to try things out will not
be caught by this check. Never put an API key in a shared file in the first
place.

There are three ways to provide the API key (see `sumiq.local.yaml.example`
for details):

1. The `SUMIQ_REDASH_API_KEY` environment variable
2. `redash.api_key` in `sumiq.local.yaml` (supports `${env:VAR}` expansion)
3. `redash.api_key_command` in `sumiq.local.yaml` — stdout of an external
   command (e.g. the 1Password CLI)

`api_key` and `api_key_command` are mutually exclusive.

### Masking can't be weakened from local config

Masking is a safety mechanism, and the structure specifically prevents
`sumiq.local.yaml` from weakening what `sumiq.yaml` enforces.

- Rules apply as the **union** across all layers (local only adds rules, it
  never removes or overrides shared ones).
- If multiple rules match the same column, **the strongest method wins**
  (`drop > redact > null > hash > partial > none`).
- Overriding `default_action` (how unmatched columns are treated) is only
  ever allowed to make it **stricter**, never looser.
- **`method: none` (an explicit allow) can only be written in the shared file
  (`sumiq.yaml`).** It's meant for allowlist setups (`default_action:
  redact`) where specific columns are deliberately let through — allowing it
  from local config would itself be a way to weaken the policy.
- A rule can be scoped to specific data sources with `data_sources: [name,
  ...]`; omitting it applies the rule to every data source.

The list above is not exhaustive — see
[What unreviewed layers may not write](docs/configuration.md#what-unreviewed-layers-may-not-write)
for the full set, which also covers methods weaker than `redact` in an
allowlist scope, reusing a reviewed data source's `id` under a new name, and
`alias_guard: off`.

Column-name patterns are glob by default (`*` matches any run of characters,
`?` matches a single character, matching is case-insensitive). Patterns
containing `[` are rejected as an error. To match part of a column name, use
the `regex:` prefix instead (also case-insensitive).

### Renaming a column with `AS` doesn't remove its mask

Rules match against **column names**, and column names are decided by the
query. On its own, `SELECT email AS contact FROM users` returns a column named
`contact`, which `patterns: ["email"]` doesn't match.

So sumiq reads the SQL, collects the column names each result column **may
derive from**, and applies the strongest mask among them (propagation). This
covers `AS`, the `AS`-less form, CTEs, subqueries, and each branch of a
`UNION`:

```sql
WITH u AS (SELECT id, email AS contact FROM users)
SELECT contact AS c2 FROM u
```

`c2` derives from `contact`, which derives from `email`, so the rule on
`email` applies to `c2`. When a mask comes from propagation, the notification
on stderr says where it came from:

```
Masked: c2 (redact, email 由来)
```

Two things follow from how this is built:

- **The analysis is deliberately over-approximate.** Exact column-level
  lineage can't be resolved without a schema catalog (`*` can't be expanded),
  so unrelated names — table names, or a type name inside a `CAST` — can end
  up counted as sources. The only consequence is masking more than necessary.
  Scopes are flattened too: same-named aliases in different subqueries are
  treated as one.
- **It doesn't stop deliberate circumvention.** Anyone who can build values
  dynamically can defeat it. As with "The data source allowlist is not a
  security boundary" below, this protects against accidents, not against the
  person writing the query.

#### `alias_guard` — queries whose columns can't be traced

sumiq **refuses to run a query and never sends a request to Redash** when it
can't trace the result columns back to their sources:

- the SQL can't be read (unbalanced quotes / comments / parens, multiple
  statements, or a string literal whose end depends on the dialect);
- it contains no `SELECT` at all (non-SQL query runners, `SHOW`, `CALL`);
- an expression has no determinable output name and can't be matched
  positionally either (the item count doesn't equal the result column count,
  or the select list also contains `*`);
- a column alias list renames the columns — `WITH q(c) AS (...)`,
  `(...) AS x(c)`, `CROSS JOIN UNNEST(arr) AS t(v)`. The new name appears
  nowhere inside the inner `SELECT`, so there is nothing to trace it to. Name
  the columns with `AS` inside the inner `SELECT` instead.

Loosen that per data source:

```yaml
data_sources:
  - name: mongo
    id: 9
    alias_guard: off      # default is strict
```

`off` only stops the refusal — propagation still applies to whatever *was*
analyzed — and prints a warning on every run. **For non-SQL data sources this
is a breaking change:** they need `alias_guard: off` added. Like every other
mask-weakening setting, `off` can only be written in the shared file
(`sumiq.yaml`).

#### `propagation_exempt_functions` — stopping propagation

Without this, `SELECT count(email) AS n` makes `n` inherit `email`'s mask.
List the functions whose output can't carry the original value:

```yaml
masking:
  propagation_exempt_functions:
    - name: count
      note: "Only a row count comes out, never the value itself."
```

- **The list is empty by default — not even `count` is built in.** A weakening
  that isn't written in the config can't be traced back from the config when
  something does leak.
- **Watch out for `min` / `max` / `sum` / `avg`.** For a group with few rows
  they return the original value itself (with one row, `sum` *is* the value).
  sumiq can't decide which functions are safe; that's a team judgment.
- Names are matched **exactly** and case-insensitively. No globs and no
  `regex:` (`count*` would let through a user-defined `count_raw_emails`),
  and schema-qualified calls such as `pg_catalog.count` don't match.
- **It only stops propagation.** Matching against the output column name and
  `default_action` still apply: under `default_action: redact`, `n` is still
  `****` unless you also open a `method: none` hole for it. And only the
  identifiers appearing *inside* the exempt call are stopped —
  `count(email) OVER (PARTITION BY email)` still propagates through the
  second `email`.
- Like `method: none`, it can only be written in the shared file. Whenever it
  actually stops a mask, the notification says so:

```
Exempted: n (none, count が email の伝播を止めた)
```

### `hash` uses a random salt per run — values don't match across runs

`hash` replaces a value with the first 12 characters of
`sha256(salt + value)`. **The salt is generated randomly for each run.** It's
consistent within a single run, so you can count or join on hashed values
within that run's output. But **a hash from one run cannot be matched
against a hash from a different run**, even if the underlying value is the
same. This is intentional — a fixed or shared salt would make low-cardinality
values recoverable by brute force, and there's no plan to change that.

### `auto_limit` isn't reliable — `max_rows` is the actual safety net

`query.auto_limit` (default `true`) is just an **optimization** that invokes
Redash's own "LIMIT 1000"-equivalent feature. It **silently does nothing** for
queries containing CTEs or for non-SQL data sources (and on Oracle / SQL
Server it actually breaks the query, so set `auto_limit: false` for those
individually).

**The safety net that actually works is `query.max_rows`.** It's enforced
client-side after fetching, so it applies even in cases where `auto_limit`
doesn't. What happens when it's exceeded is controlled by `query.on_exceed`
(default `error`). `truncate` can lead to mistaking a partial result for the
full result set, so opt into it explicitly only when you need it.

### The data source allowlist is not a security boundary

Restricting `-d` to the data source names defined in config exists to catch
mistakes and make the reviewed scope explicit — **it is not access control.**
Anyone with the underlying Redash API key can bypass it entirely with `curl`
or similar. Likewise, running against a locally-defined data source (one
added under `sumiq.local.yaml`'s `data_sources`) prints a warning every time,
since its masking policy hasn't gone through team review — but it doesn't
block the run.

## Output formats

`--format table` (default) / `json` / `csv`.

| method    | table            | json                 | csv         |
| --------- | ---------------- | -------------------- | ----------- |
| `redact`  | `****`           | `"****"`             | `****`      |
| `partial` | kept portion     | same (as a string)   | same        |
| `hash`    | first 12 hex chars | same (as a string) | same        |
| `null`    | `NULL`            | `null`               | empty field |
| `drop`    | column omitted    | key omitted          | omitted from header too |

Values masked by `redact` / `partial` / `hash` are always output as strings
(the original type is not preserved). **`null` is the exception: in JSON it
becomes a real JSON `null`, not the string `"null"`.** Unmasked columns keep
their original type.

**`method: null` collides with YAML's bare `null` literal, so write it
quoted as `method: "null"` in config files.** Forgetting the quotes makes it
parse as an empty value, which surfaces as a confusing "method not
specified" error.

### `csv` cannot distinguish `null` from an empty string

This is a limitation of the CSV format itself, and `sumiq` doesn't work
around it. If you need to tell a `NULL` value apart from an empty string,
use `json` output instead.

## Viewing unmasked results in Redash (`--save`)

`sumiq query --save` also registers the SQL as a saved query in Redash and
prints its URL to stderr, after the masked result has been written:

```
Masked: email (partial), memo (redact)
Dropped: --
Exempted: --
Rows: 342
Saved: https://redash.example.com/queries/123 (draft)
```

The agent only ever sees the masked result and the URL. A human opens the URL
and runs the query in Redash to see the raw values — who can see them is
decided by Redash's own permissions (groups × data sources), not by `sumiq`.

- Without `--save`, nothing is saved and no extra requests are sent.
- The saved query is created as a **draft** tagged **`sumiq`**, named
  `sumiq: <hash>` where the hash is derived from the data source ID and the
  exact SQL text. Running the same SQL again reuses your existing saved query
  (`(draft, 既存を再利用)`) instead of creating a new one. Whitespace is not
  normalized, so reformatted SQL creates a new saved query.
- The query result is still fetched ad-hoc. The saved query carries the same
  `apply_auto_limit`, so Redash can attach the latest result of the same SQL to
  it; if the page opens without a result, press **Execute** in Redash.
- **You can't save to a data source your Redash user has view-only access
  to.** Redash rejects it (403). The masked result is still printed, but
  `sumiq` exits non-zero so the failure isn't mistaken for success.
- Clean up by filtering the Redash query list on the `sumiq` tag and archiving
  what you no longer need.

### Naming and overwriting saved queries (`--name`, `--save-to`)

```
$ sumiq query -d analytics --save --name "Monthly sales" "SELECT ..."
Saved: https://redash.example.com/queries/123 (draft)

$ sumiq query -d analytics --save-to 123 "SELECT ... -- revised"
Saved: https://redash.example.com/queries/123 (draft, 上書き)
```

- `--name <name>` sets the saved query's name instead of `sumiq: <hash>`. It
  must be used with `--save` or `--save-to`, must not be blank, and must be at
  most 255 characters. Reuse still requires an exact match, now on the name you
  gave: the same name and the same SQL reuse the existing saved query, a
  different name creates a new one.
- `--save-to <id>` overwrites an existing saved query, identified by the Redash
  query ID at the end of the `Saved:` URL. `--save` is not required (it may be
  given too). The SQL and
  `apply_auto_limit` are replaced; the name changes only when `--name` is given.
  Other query options (such as parameters) are kept, and a draft stays a draft
  while a published query stays published (`(公開済み, 上書き)`).
- `sumiq` refuses to overwrite, without changing anything, a query that does not
  carry the `sumiq` tag, is archived, or uses a data source other than `-d`.
  `sumiq` does not check who owns the query: Redash lets the owner or an admin
  modify it, so with an admin API key `--save-to` can overwrite another user's
  `sumiq`-tagged query.
- `sumiq` does not detect conflicting edits. If someone edited the query in
  the Redash UI since `sumiq` last wrote it, `--save-to` replaces their SQL
  without warning.
- The target is checked after the masked result has been printed, like any
  other save. If the overwrite fails, the result is still printed and `sumiq`
  exits non-zero.

This is a convenience, not a security boundary: an agent holding the API key
can fetch the saved query's raw results from the Redash API directly (see
[The data source allowlist is not a security boundary](#the-data-source-allowlist-is-not-a-security-boundary)).

## Documentation

- [Configuration file reference](docs/configuration.md) — the full config file
  schema
- [`docs/adr/`](docs/adr) — architecture decision records, i.e. why things are
  the way they are

## License

[MIT](LICENSE)
