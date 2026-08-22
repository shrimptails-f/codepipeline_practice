# 今回やりたいこと

GitHub の変更を起点に、簡素な ECS Fargate アプリケーションを継続デプロイできる状態を目指す。

## 想定フロー

1. GitHub の対象ブランチへの変更を検知する。
2. アプリケーションの Docker イメージをビルドする。
3. ビルドしたイメージを ECR へ push する。
4. push したイメージを使うように ECS タスク定義を更新する。
5. ECS Fargate サービスへ新しいタスク定義を反映する。

## 前提

- ネットワーク関連リソースは `network` 側で先にデプロイする。
- ECSタスク定義作成時に ECR リポジトリのイメージが必要なため `network` 側で先に作成する。
- `application` 側は ALB、ECS、CodePipeline に責務を絞る。

## 設計判断

- `network` と `application` は別の CDK アプリとして分離する。
- `network` 側で VPC と ECR を先にデプロイし、`application` 側で ALB、ECS、CodePipeline を扱う。
- `application` から `network` のリソースを参照する方法は、CloudFormation の Export/Import を採用する。
- 構成図の生成は `cdk-dia` を採用する。
- GitHub の対象リポジトリは `https://github.com/shrimptails-f/codepipeline_practice` とし、定数で扱う。
- GitHub のブランチは `develop` を `dev` 環境、`stage` を `stg` 環境に対応づける前提とする。
- `dev` や `stg` などの環境差分は config で吸収する。
- `dev` と `stg` は同一の AWS アカウントに配置する。
- 各種 AWS リソース名は AWS の命名制約に合わせて `dev-codepipeline-practice-<resource>` の形式で統一する。
- 現時点でデプロイ対象とするのは `dev` のみとし、`stg` は将来の拡張を見据えた構成だけ用意する。
- ECS のタスクはパブリックサブネットに配置する。ECS をプライベートサブネットにすると NAT Gateway などのコストがかかるため、今回は技術検証を優先してパブリックサブネットを採用する。
- ALB はインターネット公開とする。
- コンテナの公開ポートは `80` のみとし、今回は HTTP のみを扱う。
- Fargate の CPU / メモリは起動が遅くならないように最小構成の 4 倍を採用する。
- 最小構成で技術検証したいため、今回は独自ドメインは設定せず ALB で代用する。

## 構成図

- CDK からの構成図生成には `cdk-dia` を使う。
- `network` と `application` にはそれぞれ `cdk.json` を置き、`cdk synth` や `cdk deploy` を `--app` なしで実行できる前提とする。
- 図生成は `cdk synth` 後に `npx cdk-dia` を実行する前提とする。
- `network` と `application` は CDK アプリが分かれているため、構成図も分けて出力する前提とする。

## 設計書

- [ディレクトリ構成](/home/dev/backend/docs/directory-structure.md)
- [CodePipeline 設計](/home/dev/backend/docs/pipeline-design.md)
