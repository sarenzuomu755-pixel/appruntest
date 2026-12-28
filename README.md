# appruntest

さくらの AppRun Shared で Go の HTTP サーバーを動かすサンプルです。
[元のサンプル](https://github.com/sundaypeople/qiita-apprun-github-actions-guide)をもとにしています。

| パス | GET の応答 |
| --- | --- |
| `/` | 200 と `<h1>Hello AppRun Shared</h1>` |
| `/healthz` | 200 と `ok`。HTTP サーバーの応答を確認できます。 |

どちらも HEAD に対応します。未定義のパスは 404、上記のパスで GET・HEAD 以外のメソッドは 405 を返します。

## ローカルで確認する

macOS または Linux のターミナルで、リポジトリのルート（go.mod のある場所）から実行します。
Go 1.25.3 以上を使う場合は、テスト後にサーバーを起動します。

```sh
go test ./...
go run .
```

Docker を使う場合は次の手順で起動します。ビルド中に Go のテストが実行されます。

```sh
docker build -t appruntest .
docker run --rm -p 127.0.0.1:8080:8080 appruntest
```

別のターミナルで応答を確認します。停止するには起動した端末で Ctrl+C を押します。

```sh
curl -i http://127.0.0.1:8080/
curl -i http://127.0.0.1:8080/healthz
```

## AppRun Shared へのデプロイ

[Release](.github/workflows/release.yml) は main への push または手動実行で、コンテナイメージをレジストリに登録し、AppRun Shared にデプロイします。
事前に GitHub Actions の設定で以下を登録してください。

- Variables に `CONTAINER_REGISTRY_URL`、`CONTAINER_REGISTRY_USERNAME`
- Secrets に `CONTAINER_REGISTRY_PASSWORD`、`APPRUN_ACCESS_TOKEN`、`APPRUN_ACCESS_SECRET`

既存のアプリ名とイメージ名はともに `qiita-apprun-github-actions-guid` です。
マージ前にデプロイ先と、ヘルスチェックのパスが `/` または `/healthz` になっていることを確認してください。
