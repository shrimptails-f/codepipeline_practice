# ディレクトリ構成

本書はディレクトリ構成をまとめた文書です。

```
infra/                  // CDK インフラ全体のルート
├── go.mod              // インフラ用 Go モジュール定義
├── go.sum              // Go 依存関係のロックファイル
├── common/             // 共通定数と環境ヘルパー
│   ├── const.go        // 共通の定数値
│   └── env.go          // 共通の環境識別子
├── network/            // 基盤ネットワーク用のインフラアプリ
│   ├── main.go         // network デプロイ用 CDK エントリポイント
│   ├── config/         // 環境別の network 設定
│   │   ├── config.go   // network 設定の型と検証
│   │   ├── dev.go      // dev 用の network 設定値
│   │   ├── stg.go      // stg 用の network 設定値
│   │   └── load.go     // 環境名ごとの network 設定読込
│   ├── stacks/         // デプロイ単位の network stack
│   │   ├── network.go  // network stack 定義
│   │   └── ecr.go      // ECR stack 定義
│   └── constructs/     // 再利用する network construct
│       └── vpc.go      // VPC construct 定義
└── application/        // アプリ配送用のインフラアプリ
    ├── main.go         // application デプロイ用 CDK エントリポイント
    ├── config/         // 環境別の application 設定
    │   ├── config.go   // application 設定の型と検証
    │   ├── dev.go      // dev 用の application 設定値
    │   ├── stg.go      // stg 用の application 設定値
    │   └── load.go     // 環境名ごとの application 設定読込
    └── stacks/         // デプロイ単位の application stack
        ├── alb.go      // ALB stack 定義
        ├── ecs.go      // ECS stack 定義
        └── pipeline.go // CodePipeline stack 定義
```
