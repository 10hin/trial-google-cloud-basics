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

## dev イメージ

`terraform/1-dev/echo` を適用すると、`main` への push で
`apps/echo/**` に変更があったときに Cloud Build が `Dockerfile.dev` を使ってビルドします。
イメージは `asia-northeast1-docker.pkg.dev/trial-gc-basics-dev/echo/echo:<コミットSHA>`
に push されます。先に `terraform/0-terraform-backends` と
`terraform/1-dev/artifact-repositories` を適用し、Cloud Build に GitHub リポジトリを接続してください。

ローカルで確認するには、リポジトリルートから実行します。

```sh
docker build -f apps/echo/Dockerfile.dev -t echo:dev apps/echo
docker run --rm -d --name echo-dev --cap-add=SYS_PTRACE -p 127.0.0.1:8080:8080 echo:dev
curl -i http://localhost:8080/readiness
docker exec -it echo-dev dlv connect 127.0.0.1:40000
docker stop echo-dev
```

アプリは Delve への接続を待たず起動します。Delve からブレークポイントを設定でき、
デバッグ中は `/src/echo` のソースを参照できます。Go の最適化とインライン化を無効にし、
パニック時は全ゴルーチンのスタックを出力します。`docker exec` から
`ps`、`ss`、`strace` も使えます。
