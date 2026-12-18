# Coding Rules

## Hashing

パスワード・リフレッシュトークンは SHA-256 → bcrypt の2段階ハッシュ。

```go
// user/internal/repository/hash.go
repository.Hash(plain string) (string, error)
repository.Compare(hashed, plain string) bool
```

## Logging

`log/slog` を使用。必ず Context を渡すこと。

```go
slog.InfoContext(ctx, "message", slog.String("key", val))
slog.ErrorContext(ctx, "message", slog.Any("error", err))
```

TraceID はミドルウェアで context に注入済み（`pkg/tracing`）。

## Error Handling

- アプリケーションエラーは `model/apperror/` に定義
- ハンドラーでは `errors.Is` で判定してHTTPステータスを分岐

```go
if errors.Is(err, apperror.ErrInvalidCredentials) {
    ctx.JSON(http.StatusUnauthorized, ...)
}
```

## Transaction

```go
// 開始
txCtx := shared.TxWithContext(ctx, tx)

// 取得（repository層でcontextから取り出す）
tx := shared.TxFromContext(ctx)
```

`TransactionManager.WithTransaction` 経由で使用する。

## DB Client

- user / box / sync: `pgxpool`（`user/internal/shared/db_client.go`）
- dex: `pgxpool` + `gorm`（`dex/internal/shared/db_client.go`）

## Middleware

リクエストには必ず `TraceMiddleware()` を適用すること（router登録時に `Use`）。

## DI（box サービス）

box サービスは `google/wire` を使用した DI 構成。

```bash
cd box && go generate ./...   # wire_gen.go の再生成
```

## Git

- コミットメッセージに `Co-Authored-By: Claude ...` 等の Claude の attribution を**付けない**（GitHub のコントリビューションに載るため）
- PR の説明文にも Claude の署名（`Generated with Claude Code` 等）を付けない

## Claude の作業

- ユーザーの指示があるまで、サブエージェント（web-fetch エージェント等）で Web ページを取得しない（トークン消費が大きいため）。外部の確認が必要なときは、先に取得してよいかユーザーに確認する
