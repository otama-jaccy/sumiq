# Changelog

## [1.1.0](https://github.com/otama-jaccy/sumiq/compare/v1.0.0...v1.1.0) (2026-12-01)


### Features

* **output:** 上書きした保存クエリを (draft, 上書き) / (公開済み, 上書き) と出す ([ae20a70](https://github.com/otama-jaccy/sumiq/commit/ae20a70e5e504ecc7215bd966a045e76ff6f1763)), closes [#52](https://github.com/otama-jaccy/sumiq/issues/52)
* **query:** --name で保存クエリに名前を付け、--save-to で既存の保存クエリを上書きする ([56d6b76](https://github.com/otama-jaccy/sumiq/commit/56d6b7630b337548a81a73899ea7c4ade2b10664))
* **query:** --name と --save-to を追加する ([5f9817c](https://github.com/otama-jaccy/sumiq/commit/5f9817c3d2f6832f61268e17599dd71247debb65)), closes [#52](https://github.com/otama-jaccy/sumiq/issues/52)
* **redash:** 既存の保存クエリを ID で上書きする Client.Overwrite を追加 ([3bfe9c9](https://github.com/otama-jaccy/sumiq/commit/3bfe9c94e0f1ec6f74809f878a0841e900b71f06)), closes [#52](https://github.com/otama-jaccy/sumiq/issues/52)


### Bug Fixes

* **redash:** --save-to の上書きで version による衝突検出をやめる ([eb29fd2](https://github.com/otama-jaccy/sumiq/commit/eb29fd2e44c57302d8ed5bf26851b175fe9662e9))
* 上書き先の取得の打ち切りを別の段にし、エラー文言の重複をなくす ([a228dcf](https://github.com/otama-jaccy/sumiq/commit/a228dcf7babf4689a38393313d992e43d779a88b)), closes [#52](https://github.com/otama-jaccy/sumiq/issues/52)

## 1.0.0 (2026-10-02)


### Features

* **app:** Init を実装する ([1d5fcf5](https://github.com/otama-jaccy/sumiq/commit/1d5fcf526ad89343023aee93cb85619443f8b515))
* **app:** query 実行のドメインロジックを実装 ([d4841cb](https://github.com/otama-jaccy/sumiq/commit/d4841cbf591f1761064bfaca73ecdd7a8c16c0d0))
* **app:** sumiq init 用の埋め込みテンプレートを追加 ([b3c4b34](https://github.com/otama-jaccy/sumiq/commit/b3c4b34aecc4241ffba195d2f1628e7c5f89e8f3))
* **cli,app:** sumiq query に --save を追加し、結果の出力後に保存クエリを作る ([ebfeb4c](https://github.com/otama-jaccy/sumiq/commit/ebfeb4cdf3d24f16c09141cc43a4fa18950b89a8))
* **cli:** kong による query サブコマンドの定義を追加 ([fa88d5b](https://github.com/otama-jaccy/sumiq/commit/fa88d5b6422ec0db7b443c4508c9f64cc796722e))
* **cli:** sumiq init サブコマンドを追加する ([3305549](https://github.com/otama-jaccy/sumiq/commit/3305549f82b3c6a6beecc5a69a2267a07857b64f))
* **cmd:** sumiq エントリポイントを追加 ([22e20f1](https://github.com/otama-jaccy/sumiq/commit/22e20f1c762ff4e5db339a5f09cb081fba412e25))
* **config:** ADR-0003 / ADR-0004 の設定スキーマを構造体に定義する ([f013456](https://github.com/otama-jaccy/sumiq/commit/f013456cd4098730583b0d008bf6aae30dda32f4))
* **config:** alias_guard と propagation_exempt_functions を追加する ([01420e1](https://github.com/otama-jaccy/sumiq/commit/01420e1219c14cb5135e3410603b136152b291f4)), closes [#43](https://github.com/otama-jaccy/sumiq/issues/43)
* **config:** masking.rules に由来を持たせ、redact より弱い method を method: none 以外にも広げて弾く ([e3d042c](https://github.com/otama-jaccy/sumiq/commit/e3d042cd415c3a788ef80aae2a26dbf650ce391b))
* **config:** 単一ファイルの strict ロードと検証を追加する ([f510195](https://github.com/otama-jaccy/sumiq/commit/f510195dd2e852620b6ed31058decc6b425343a9))
* **config:** 複数ファイルの探索・レイヤードマージと安全ガード ([8fb0118](https://github.com/otama-jaccy/sumiq/commit/8fb0118278db6abd4a506138a43065b6c3481d79))
* **config:** 複数ファイルの探索とレイヤードマージを実装する ([433581a](https://github.com/otama-jaccy/sumiq/commit/433581a6d76633dfceda7b809fe99a443a42003f))
* **config:** 設定スキーマの構造体定義と単一ファイルの strict ロード ([78fe108](https://github.com/otama-jaccy/sumiq/commit/78fe108b75731ebac321b9b09a1227fc5f288c6c))
* data-sources list サブコマンドを追加 ([34dc5b7](https://github.com/otama-jaccy/sumiq/commit/34dc5b77ea65a62990582c48756ba716d5ce9bb9))
* data-sources list サブコマンドを追加 ([255fb2a](https://github.com/otama-jaccy/sumiq/commit/255fb2afe2a38223972683a95b6c60578c68583b)), closes [#33](https://github.com/otama-jaccy/sumiq/issues/33)
* Issue 実装スキル /work-issue を追加 ([4e1c397](https://github.com/otama-jaccy/sumiq/commit/4e1c397595f71e38be86df072c763b4cfc104414))
* **mask:** マスクルールの適用エンジンを実装する ([2862f4c](https://github.com/otama-jaccy/sumiq/commit/2862f4cbdccb0c49d5ba97e5631a2de5d4fa96f3))
* **mask:** 列名のパターンマッチを実装する ([661f3b0](https://github.com/otama-jaccy/sumiq/commit/661f3b081e9397d036dba4b74207670b696bc9dc))
* **mask:** 別名で改名された列にマスクを伝播する ([caa0ebb](https://github.com/otama-jaccy/sumiq/commit/caa0ebba819dbdc0c5b70af630bc07696e497eb2)), closes [#43](https://github.com/otama-jaccy/sumiq/issues/43)
* **output:** table / json / csv レンダラを追加 ([17bba00](https://github.com/otama-jaccy/sumiq/commit/17bba00d79a763900532699511f7e6d6c9599253)), closes [#5](https://github.com/otama-jaccy/sumiq/issues/5)
* **output:** 保存クエリの URL を stderr のサマリに出す WriteSaved を追加する ([0dadbcd](https://github.com/otama-jaccy/sumiq/commit/0dadbcd0efafd136fe1fde2bddfe3b49d160058d))
* **redash:** ad-hoc クエリ実行クライアントを実装する ([007cb87](https://github.com/otama-jaccy/sumiq/commit/007cb878667ff5a9ffb859f4bdcbdf4c388bd22a))
* **redash:** fetchでmax_rowsを取得中に打ち切り、応答本文にバイト上限を設ける ([ca205b8](https://github.com/otama-jaccy/sumiq/commit/ca205b869179bcc49e7bc2e9d9f428ca39fb62f0)), closes [#16](https://github.com/otama-jaccy/sumiq/issues/16)
* **redash:** Redash ad-hoc クエリ実行クライアント ([16b57ec](https://github.com/otama-jaccy/sumiq/commit/16b57ec87a8e458907f876da4aa24b33bcd532f5))
* **redash:** wait のポーリングで一時的な失敗をリトライする ([66608d6](https://github.com/otama-jaccy/sumiq/commit/66608d6c0f3a099834527accf9bcaeef9c513efc))
* **redash:** 保存クエリに ad-hoc 実行と同じ apply_auto_limit を載せる ([a651010](https://github.com/otama-jaccy/sumiq/commit/a6510108902ddbe75d7d8a15368d4b873b3a21bf))
* **redash:** 保存クエリを draft で作成・再利用する Client.Save を追加する ([3f3736a](https://github.com/otama-jaccy/sumiq/commit/3f3736aa4f42507afa4b61280b5ea8c504805e38))
* **rowguard:** auto_limit と max_rows の行数ガードを実装 ([1d479e7](https://github.com/otama-jaccy/sumiq/commit/1d479e735c9579cc125590e02851f21eeeacf69a)), closes [#6](https://github.com/otama-jaccy/sumiq/issues/6)
* **rowguard:** 行数ガード (auto_limit / max_rows) の実装 ([c9359f1](https://github.com/otama-jaccy/sumiq/commit/c9359f1a69153185f4ed857e50e398b20c651a41))
* **skill:** /work-issue に /code-review によるセルフレビュー工程を追加 ([ad2bd96](https://github.com/otama-jaccy/sumiq/commit/ad2bd96405df87170bf0c350b3f60b3c94a54c8b))
* **skill:** /work-issue に /code-review によるセルフレビュー工程を追加 ([f251b3c](https://github.com/otama-jaccy/sumiq/commit/f251b3cb06b28c2e253291714b8195454fc06074))
* **sqlalias:** SQL から結果列の由来になりうる列名を取り出す ([e8f44e7](https://github.com/otama-jaccy/sumiq/commit/e8f44e7fef6bf3e5f6cefa6521936192c5189a92)), closes [#43](https://github.com/otama-jaccy/sumiq/issues/43)


### Bug Fixes

* /code-review で見つかった伝播の穴を塞ぐ ([134d75e](https://github.com/otama-jaccy/sumiq/commit/134d75ebaa9de00720556e6f892a4498fd4582dc)), closes [#43](https://github.com/otama-jaccy/sumiq/issues/43)
* **config:** internal/config のレビュー漏れ3点を是正する ([61ac752](https://github.com/otama-jaccy/sumiq/commit/61ac7529782308001ec78f48e9eda0be642f4465))
* **config:** セルフレビューで見つかった探索と安全ガードの穴を塞ぐ ([c9aff5e](https://github.com/otama-jaccy/sumiq/commit/c9aff5e4e8af68e96a0f3f2e1f3f5e9c4dab02d9))
* **config:** データソース別名によるマスク回避と git 検査の穴を塞ぐ ([2494219](https://github.com/otama-jaccy/sumiq/commit/2494219a68d4ecc40b4dc62d9757039491c8b6f0))
* **config:** データソース単位 default_action の引き下げを全レイヤ対象に禁止 ([90e52ea](https://github.com/otama-jaccy/sumiq/commit/90e52ea264ab43ebb2a1176c9a31253ec0653aed))
* **config:** 共有設定の複数ファイル化で生じた退行を直す ([a4277d3](https://github.com/otama-jaccy/sumiq/commit/a4277d3ca2e86f938fbb59f7abda6f2f9e6c3041))
* **config:** 探索の shadowing と git 判定の fail-open を塞ぐ ([1f0ee31](https://github.com/otama-jaccy/sumiq/commit/1f0ee31e17de7d5f996a598a29ead0d1c5fa143a))
* data_sources[].paused の実際の型（0/1 の数値）に合わせる ([f8530d4](https://github.com/otama-jaccy/sumiq/commit/f8530d4f0b1d60ff36be6d032534e09a822e8197))
* ListDataSources のタイムアウトを classifyContextErr で分類する ([aa887b6](https://github.com/otama-jaccy/sumiq/commit/aa887b683c56c97b58837e47316a79af2d4de79c))
* **mask:** 2周目のセルフレビューで見つかった穴を塞ぐ ([25435b8](https://github.com/otama-jaccy/sumiq/commit/25435b8394be5784f8ddcd4a60e13d950e963239))
* **mask:** method: none に regex: を書けないようにする ([c67f239](https://github.com/otama-jaccy/sumiq/commit/c67f239147bfffc5f3e7706ad4d478cae9ff4f7b))
* **mask:** セルフレビューで見つかった穴を塞ぐ ([4502e8c](https://github.com/otama-jaccy/sumiq/commit/4502e8c27df104e354731e18d9bcd11faf35eeda))
* **output:** /code-review high の指摘を反映 ([0c29997](https://github.com/otama-jaccy/sumiq/commit/0c29997b3ae44870b21f04997d2f4baf05aa44da))
* **redash:** code-review medium の指摘を反映 ([46cf2d2](https://github.com/otama-jaccy/sumiq/commit/46cf2d2cab894216fb5e2f70ba3b8f18cd8b35fb))
* **redash:** draft への更新が打ち切られても作成済みの保存クエリの URL を残す ([1d18221](https://github.com/otama-jaccy/sumiq/commit/1d18221ea27daaf73b6d3c9f250fc9c6b263c0b9))
* **redash:** fetchでmax_rowsを取得中に打ち切り、応答本文にバイト上限を設ける ([a7161d0](https://github.com/otama-jaccy/sumiq/commit/a7161d0072a25b0ab2441a4382a501e36662e17d))
* **redash:** エンドポイントのエスケープ保持と締切の errors.Is 対応 ([38d5b68](https://github.com/otama-jaccy/sumiq/commit/38d5b68a6c0e8fd570f42de6df46e4e673d74dd4))
* **redash:** セルフレビューで見つかった漏れと取り違えを塞ぐ ([a728d12](https://github.com/otama-jaccy/sumiq/commit/a728d128f96740f3a7b2b1086cc6bda26270a056))
* **redash:** タイムアウトの説明を段ごとに分ける ([b2484dc](https://github.com/otama-jaccy/sumiq/commit/b2484dc929fb9fbbb8eae83515ca3efa54dffe44))
* **rowguard:** /code-review high の指摘を反映 ([17f6a4a](https://github.com/otama-jaccy/sumiq/commit/17f6a4ab1308f579d74e093d9c55e4b2d83fe7ae))
