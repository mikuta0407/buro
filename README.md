# buro

日本語 | [English](README.en.md)

Claude Code などの**コーディングエージェントが、自分のタスク・途中経過・調べたことを管理するための CLI** です。
記録先は [Buropher](https://github.com/mikuta0407/buropher) または Redmine のチケットと Wiki で、REST API だけを使います。

Markdown の ToDo が肥大化したり、更新し忘れたりするのを避けるために作りました。

- 出力が短く、番号ではなく名前（「待ち」「高め」など）で指定できる
- 書き込んだ後に読み直し、権限やワークフローで黙って無視された変更をエラーにする
- 長い Wiki ページを、見出しごとに読み書きできる
- 使い方と運用の決まりを書いた Claude Code の skill が入っている（`buro skill install`）

| リポジトリ | 役割 |
|---|---|
| [buropher](https://github.com/mikuta0407/buropher) | チケットシステム（サーバー） |
| **buro** | エージェント用の CLI、skill、サーバーの設定例 |
| [buro-sync](https://github.com/mikuta0407/buro-sync) | GitHub の PR の動きをチケットに反映する（任意） |

## 導入

```sh
go install github.com/mikuta0407/buro@latest
```

ビルド済みのバイナリは [Releases](https://github.com/mikuta0407/buro/releases) にあります。

`~/.config/buro/config.json`（600）に、サーバーとプロジェクトを書きます。

```json
{
  "url": "https://tasks.example.com",
  "api_key": "エージェント用ユーザーの API キー",
  "projects": { "~/projects/myapp": "myapp" }
}
```

**サーバーの準備（ステータス、欄、ロール）から `CLAUDE.md` の書き方までは [docs/setup.md](docs/setup.md)** にあります。

## 使い方

ディレクトリを管理対象に加えます。Claude Code に「このディレクトリも buro で管理して」と頼んでも、同じことができます。

```sh
buro init myapp                             # 既存のプロジェクトに対応づける
buro init myapp -create -name "My app"      # 無ければ非公開で作る（プロジェクトを作る権限が必要）
```

```sh
buro list                                   # 開いているチケット
buro show 12                                # 本文、PR、直近のコメント 5 件
buro add "ログイン画面を直す" -d - < body.md
buro start 12                               # 「作業中」にする
buro note 12 "原因は…。次は…"               # 途中経過
buro update 12 -s 待ち -pr https://github.com/o/r/pull/34 -m "レビュー待ち"
buro done 12 -m "abc1234 で修正。go test ./... を確認"
buro wiki search ldap signing               # 全ページから、すべての語を含む行
buro wiki show Active_Directory "DNS"       # 必要な節だけ
```

すべてのコマンドは `buro help` に出ます。

## 設定

| キー | 既定 | |
|---|---|---|
| `url` | | サーバーの URL。localhost 以外は https だけ |
| `api_key` | | エージェント用ユーザーの API キー |
| `projects` | | ディレクトリ → プロジェクトの識別子。いちばん近い親を使う。`-p` でも指定できる |
| `start_status` / `done_status` | `作業中` / `完了` | `buro start` / `buro done` で付けるステータス |
| `pr_field` | `PR` | PR の URL を入れるカスタムフィールド（1 行に 1 つ） |
| `auto_close_field` | `マージで完了` | 「PR がすべてマージされたら完了にしてよい」を表すカスタムフィールド |

環境変数 `BURO_URL`、`BURO_API_KEY`、`BURO_PROJECT`、`BURO_CONFIG`（設定ファイルの場所）が優先します。

## ライセンス

GPL-2.0-or-later（[LICENSE](LICENSE)）
