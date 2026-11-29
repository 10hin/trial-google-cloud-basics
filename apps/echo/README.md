# echo

Go 1.22 以降で起動できます。外部ライブラリは不要です。

```sh
cd apps/echo
go run .
```

デフォルトのポートは `8080` です。環境変数 `PORT` で変更できます。

- `/echo`、`/echo/`、`/echo/` 配下は任意の HTTP メソッドを受け付けます。メソッド、リクエスト URI、パス、クエリ、HTTP バージョン、ホスト、ヘッダー、本文を JSON で返します。複数の値を持つクエリとヘッダーは配列で返します。
- 本文が UTF-8 の場合は文字列として返します。UTF-8 でない場合は Base64 に変換します。形式は `body_encoding` に入ります。
- `HEAD` のレスポンスは HTTP の仕様に従い、本文が空になります。
- `GET /readiness` と `GET /liveness` は空の本文で HTTP 200 を返します。

```sh
curl -X PATCH 'http://localhost:8080/echo/example?tag=a&tag=b' -d 'hello'
curl -i http://localhost:8080/readiness
curl -i http://localhost:8080/liveness
```
