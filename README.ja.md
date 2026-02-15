# owl

ターミナルから OpenAPI スペックファイルを探索する CLI ツール。

## インストール

```bash
go install github.com/rmakiyama/owl@latest
```

ソースからビルドする場合:

```bash
git clone https://github.com/rmakiyama/owl.git
cd owl
go build -o owl .
```

## 使い方

```bash
owl [--file <path>] [--output text|json|yaml] <command>
```

### スペックファイルの解決

owl は以下の順序でスペックファイルを探します:

1. `--file` / `-f` フラグ
2. `OWL_SPEC` 環境変数
3. カレントディレクトリでの自動検出 (`openapi.yaml`, `openapi.yml`, `openapi.json`, `swagger.yaml`, `swagger.yml`, `swagger.json`)

### グローバルフラグ

| フラグ | 短縮形 | 説明 |
|--------|--------|------|
| `--file` | `-f` | OpenAPI スペックファイルのパス |
| `--output` | `-o` | 出力形式: `text` (デフォルト), `json`, `yaml` |

### コマンド

#### `tags` — タグ一覧

```bash
owl tags
```

全タグをエンドポイント数と説明とともに表示します。

#### `ls` — エンドポイント一覧

```bash
owl ls
owl ls --tag users
```

| フラグ | 短縮形 | 説明 |
|--------|--------|------|
| `--tag` | `-t` | タグでフィルタ |

#### `search` — キーワードでエンドポイントを検索

```bash
owl search user
owl search --path login
owl search --desc authentication
```

パス、サマリー、説明文、パラメータ名、リクエストボディのプロパティを横断的に検索します。マッチしたキーワードは出力内でハイライトされます。

| フラグ | 短縮形 | 説明 |
|--------|--------|------|
| `--path` | `-p` | パスのみを検索 |
| `--desc` | `-d` | サマリー/説明文のみを検索 |

#### `show` — オペレーションの詳細表示

```bash
owl show GET /users/{id}
```

特定のオペレーションの詳細を表示します: サマリー、説明文、パラメータ、リクエストボディのスキーマ、レスポンスとそのスキーマ。

## 出力形式

デフォルトの `text` 形式はターミナルに色付きテーブルを表示します。`--output json` や `--output yaml` で機械可読な出力を得られます:

```bash
owl ls -o json
owl show GET /users -o yaml
```

## ライセンス

MIT
