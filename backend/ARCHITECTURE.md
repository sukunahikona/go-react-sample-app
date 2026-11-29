# backend 階層の構成

Go製APIサーバーのアプリケーションコード一式。`go.mod`のモジュールルートはこの`backend/`。
インフラ・デプロイ関連（Dockerfile, docker-compose, DBシード等）は[`../infra/`](../infra/)に分離している。
フロントエンド(Nuxt)は[`../frontend/`](../frontend/)。

## ディレクトリ構成

```
backend/
├── main.go               起動エントリポイント
├── server.go             サーバー起動処理(Run関数)
├── router.go             ルーティング定義・DIされたcontrollerの登録
├── wire.go               wireの注入定義(wireinjectビルドタグ、コード生成の入力)
├── wire_gen.go           wireが自動生成した実際の配線コード(手動編集禁止)
├── go.mod / go.sum       モジュール定義
├── db/
│   └── db.go             DB接続(*sql.DB)の確立。DATABASE_URL環境変数を読む
└── book/                 「書籍」ドメインの全レイヤー
    ├── entity/
    │   └── book.go       ドメイン構造体(DBの行に対応するBook)
    ├── dto/
    │   ├── request/      APIリクエストの入力構造体(バインド・バリデーションタグ付き)
    │   └── response/     APIレスポンスの出力構造体、entityからの変換関数
    ├── repository/
    │   └── book_repository.go  SQL発行・DBアクセスのみを担当
    ├── service/
    │   └── book_service.go     ページング計算などのビジネスロジック。DBには触れない
    ├── controller/
    │   └── book_controller.go  HTTPリクエストの受付・バインド・レスポンス整形(ginハンドラ)
    └── provider.go        wire用のProviderSet(このドメインの全コンストラクタをまとめる)
```

## ファイル単位の責任

| ファイル | 責任 | 知っていいこと / 知ってはいけないこと |
|---|---|---|
| `main.go` | プロセスの起点。`Run()`を呼びエラーならログして終了するだけ | ビジネスロジック・DB・ルーティングの詳細を知らない |
| `server.go` | 設定読み込み(`PORT`)・DB接続・ルーター初期化・HTTPサーバー起動のオーケストレーション | 個々のSQLやHTTPハンドラの中身は知らない |
| `router.go` | どのパスにどのcontrollerを紐付けるか。ドメインが増えたらここに追記 | controllerの内部実装やDBのことは知らない |
| `wire.go` | 「どのProviderSetを使ってどの型を組み立てるか」の宣言のみ。実行はされない(wireinjectタグ) | 実装ロジックは一切持たない |
| `wire_gen.go` | `wire.go`から自動生成された実際のコンストラクタ呼び出しチェーン | 手動で編集しない(再生成は`make wire`) |
| `book/entity/book.go` | DBの`books`テーブル1行に対応する構造体定義のみ | HTTPやSQLの書き方を知らない |
| `book/dto/request/*.go` | APIクエリパラメータの受け皿とバリデーションルール(ginのbindingタグ) | entityやDB構造を知らない |
| `book/dto/response/*.go` | APIが返すJSON形状と、entityからの変換関数 | SQLやHTTPの詳細を知らない |
| `book/repository/book_repository.go` | SQL文の発行、DB行→entityへの変換のみ | ページ番号の妥当性チェックやHTTPのことは知らない |
| `book/service/book_service.go` | ページ・件数の正規化などのビジネスルール。repositoryを呼ぶだけでSQLは書かない | HTTPリクエスト/レスポンスの形は知らない |
| `book/controller/book_controller.go` | HTTPリクエストを受け取り、dto/requestにバインド→serviceを呼ぶ→dto/responseで返す | SQLを直接書かない。ビジネスルールの判断もしない |
| `book/provider.go` | このドメインのコンストラクタ(`NewBookRepository`等)をまとめた`wire.NewSet` | ロジックは持たず、宣言の集約のみ |
| `db/db.go` | `*sql.DB`のオープン・接続確認(Ping)のリトライ | どのテーブル/クエリが使われるかは知らない |

## 新しいドメインを追加する手順

1. `book/`と同じ階層構造で新ドメインのパッケージを作る(`entity`/`dto`/`repository`/`service`/`controller`/`provider.go`)
2. 新ドメインの`ProviderSet`を`wire.go`の`wire.Build(...)`に追加
3. `router.go`の`NewRouter`に新しいcontrollerを引数追加し、ルートを登録
4. `make wire`で`wire_gen.go`を再生成
