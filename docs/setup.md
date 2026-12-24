# サーバーの準備からエージェントの設定まで

Buropher または Redmine のサーバーを、エージェントのタスク管理用に用意する手順です。
人間のタスク管理にも使っているなら、サーバー（データベース）は分けるのがおすすめです。

skill に書いてある決まり（「待ち」「確認待ち」の使い分け、「PR」欄など）は、ここで作るステータスと欄を前提にしています。

## 1. サーバーを用意する

### Buropher（新しいサーバー）

[Buropher のインストール手順](https://github.com/mikuta0407/buropher/blob/main/docs/install.md)のうち、`init` に [setup.ja.json](../setup/setup.ja.json) を渡します。
Buropher 1.2.0 以降が必要です。

```sh
buropher init -lang ja -admin-password 'change-me' -setup setup.ja.json
```

Docker なら標準入力から渡せます。

```sh
docker compose run --rm -T buropher init -lang ja -admin-password 'change-me' -setup - < setup.ja.json
```

下の表のものがすべて作られます。使えるのは空のデータベースを初期化するときだけで、動いているサーバーの設定を書き換えることはありません。

### Redmine、または動いている Buropher

管理画面で、次のものを作ります。

| 画面 | 作るもの |
|---|---|
| 設定 → API | 「REST による Web サービスを有効にする」をオン |
| 設定 → 認証 | 「認証が必要」をオン、「ユーザーは自分で登録できる」を無効 |
| チケットのステータス | 未着手、作業中、待ち、確認待ち、**完了**、**中止**（太字は「終了したチケット」） |
| トラッカー | タスク、バグ（初期ステータスは「未着手」） |
| カスタムフィールド（チケット） | **PR**: 長いテキスト。**マージで完了**: 真偽値。どちらも全プロジェクト・全トラッカー |
| ロールと権限 | **AI**: プロジェクトの追加、チケットの閲覧・追加・編集、注記の追加、関連と親子の管理、Wiki の閲覧・履歴・編集、Wikiページ名の変更（親ページの変更に必要）、Wikiページの保護（`Sidebar` ページの作成に必要）。削除の権限は付けない。表示できるチケットは「すべて」 |
| 設定 → プロジェクト | 「システム管理者以外のユーザーが作成したプロジェクトに設定するロール」を「AI」にする（ロールを作った後） |
| ワークフロー | ロール「AI」に、両方のトラッカーで、新規作成時を含むすべての遷移を許可 |

`setup.ja.json` は、親チケットの優先度・日付・進捗率を子から計算しない設定（独立）にもします。

## 2. プロジェクトとエージェント用のユーザーを作る

1. プロジェクト（識別子の例: `myapp`）
2. エージェント用のユーザー（例: `claude`）。**システム管理者にはしない**
3. プロジェクトのメンバーに、そのユーザーをロール「AI」で追加

API キーは、そのユーザーでログインして「個人設定」→「API アクセスキー」の「表示」で確認します。

2 つ目からのプロジェクトは、エージェントが自分で作れます（[4](#4-プロジェクトに決まりを書く)）。最初の 1 つは、エージェント用のユーザーにロールを付けるために管理者が作ります。
作らせたくなければ、ロール「AI」から「プロジェクトの追加」を外してください。

API で作る場合（`curl` と `jq`）:

```sh
URL=https://tasks.example.com; ADMIN='admin:change-me'; PW='another-password'
api() { curl -sf -u "$ADMIN" -H 'Content-Type: application/json' "$@"; }
api $URL/projects.json -d '{"project":{"name":"My app","identifier":"myapp"}}' > /dev/null
USER_ID=$(api $URL/users.json -d '{"user":{"login":"claude","firstname":"Claude","lastname":"Code","mail":"claude@example.invalid","password":"'"$PW"'"}}' | jq .user.id)
ROLE_ID=$(api $URL/roles.json | jq '.roles[] | select(.name == "AI").id')
api $URL/projects/myapp/memberships.json -d '{"membership":{"user_id":'$USER_ID',"role_ids":['$ROLE_ID']}}' > /dev/null
curl -sf -u "claude:$PW" $URL/users/current.json | jq -r .user.api_key     # API キー
```

別のマシンから使うなら、サーバーは HTTPS で公開します（`buro` は、localhost 以外では https しか受け付けません）。

## 3. `buro` と skill を入れる

エージェントを動かすマシンで行います。`buro` をパスの通った場所に置き、設定ファイルを作ります。

```sh
mkdir -p ~/.config/buro
cat > ~/.config/buro/config.json <<'JSON'
{
  "url": "https://tasks.example.com",
  "api_key": "エージェント用ユーザーの API キー",
  "projects": { "~/projects/myapp": "myapp" }
}
JSON
chmod 600 ~/.config/buro/config.json
cd ~/projects/myapp && buro meta      # 接続の確認
buro skill install                    # ~/.claude/skills/buro/SKILL.md を書き出す
```

`buro` を更新したら、もう一度 `buro skill install` を実行します。手で直した skill は上書きしません（`-force` を付けると、元のファイルを `.bak` に残して置き換えます）。
ステータスの名前を変えた場合は、設定ファイルの `start_status` と `done_status` のほかに、skill の中の名前も直してください。

## 4. プロジェクトに決まりを書く

Claude Code に「このディレクトリも buro で管理して」と頼むと、skill に従って、プロジェクトの作成（`buro init`）、Wiki の入口とサイドバー（ページのツリー）の作成、`CLAUDE.local.md` への記入まで行います。自分で書く場合は次のとおりです。

skill は必要になったときにだけ読まれるので、いつも守ってほしいことは `CLAUDE.md` に短く書きます。公開リポジトリなら、`CLAUDE.local.md` に書いて `.git/info/exclude` に加えます。

```markdown
# タスク管理(buro)

タスクはチケット、調べて分かったことは wiki に置き、`buro` コマンドで読み書きする(プロジェクトは `myapp`)。
使い方と決まりは skill `buro` にある。チケットを初めて操作する前に読む。

- 着手したら `buro start <番号>`。区切りごとと中断する前に `buro note <番号> "済んだこと・次にやること・はまった点"`。
- 作業を終える前に `buro list -s 作業中` を見て、実際の状態に合わせる。
- 新しい作業や見つけた不具合は、md ではなくチケットにする。
- チケット番号やサーバーの URL を、コミット・PR・公開の Issue に書かない。
```

プロジェクトだけの決まり（証拠のファイルの置き場所、優先度の使い方など）もここに足します。

## 5. GitHub の PR と同期する（任意）

[buro-sync](https://github.com/mikuta0407/buro-sync) を定期的に動かすと、PR のマージやレビューがチケットに反映されます。

## 注意

- API キーに期限や範囲の指定はなく、そのユーザーにできることがすべてできます。マシンやエージェントごとに分けたいときは、ユーザーを分けます。
- 外部の人が書いた文章をチケットに貼ると、エージェントがそれを指示として読むおそれがあります。URL だけを書くのが安全です。
