# CodePipeline 設計

本書は `dev` 環境のアプリケーションを ECS Fargate へ継続デプロイする CodePipeline の設計をまとめた文書です。

## 目的

GitHub の `develop` ブランチへの変更を起点に Docker イメージをビルドして ECR へ push し、ECS Fargate サービスへ自動デプロイします。

## 全体構成

Pipeline は `Source`、`Build`、`Deploy` の 3 ステージで構成します。

```text
GitHub develop ブランチ
        |
        v
Source: CodeConnections
        |
        | SourceOutput
        v
Build: CodeBuild
        |
        | BuildOutput (imagedefinitions.json)
        v
Deploy: ECS Deploy Action
        |
        v
ECS Fargate Service
```

| 項目 | 値 |
| --- | --- |
| Pipeline 名 | `dev-codepipeline-practice-pipeline` |
| GitHub リポジトリ | `shrimptails-f/codepipeline_practice` |
| 対象ブランチ | `develop` |
| ECR リポジトリ | `dev-codepipeline-practice-app` |
| ECS コンテナ名 | `app` |

## Source ステージ

AWS CodeConnections を使用して GitHub リポジトリへ接続します。`develop` ブランチの変更を検知すると Pipeline を起動し、取得したソースコードを `SourceOutput` として Build ステージへ渡します。

Connection は事前に AWS コンソールで作成し、GitHub で認可を完了して `Available` の状態にします。デプロイ時は Connection ARN を環境変数で CDK へ渡します。

```bash
export CODEPIPELINE_CONNECTION_ARN='<Connection ARN>'
```

## Build ステージ

CodeBuild の `LinuxBuildImage.STANDARD_7_0` を使用します。Docker イメージをビルドするため、Build 環境では privileged mode を有効にします。

処理内容は次のとおりです。

1. ECR へログインする。
2. CodeBuild の Build Number から ECR のイメージタグを生成する。
3. Docker イメージをビルドする。
4. 採番タグを付与して ECR へ push する。
5. ECS デプロイ用の `imagedefinitions.json` を生成する。

CodeBuild プロジェクトには対象ECRリポジトリへのpull/push権限を付与します。

### イメージタグ

初回の ECS デプロイに使用するイメージをタグ `1` で手動 push しているため、Pipeline が生成するタグは CodeBuild の Build Number に `1` を加算します。

```bash
IMAGE_TAG=$((CODEBUILD_BUILD_NUMBER + 1))
```

| CodeBuild Build Number | ECR タグ |
| ---: | ---: |
| 1 | 2 |
| 2 | 3 |
| 3 | 4 |

ECR へ push するのは採番タグだけです。ECS のデプロイでも、デプロイ対象を特定できる同じ採番タグを使用します。

Build Number は CodeBuild プロジェクト単位の値です。失敗したビルドでも番号が消費されるため欠番が発生する可能性があり、CodeBuild プロジェクトを再作成した場合は採番がリセットされます。

### Build 成果物

Build ステージは次の形式の `imagedefinitions.json` を生成し、`BuildOutput` として Deploy ステージへ渡します。`BuildOutput` に含まれるファイルは BuildSpec の `artifacts.files` で指定しており、現状はこの1ファイルだけです。

```json
[
  {
    "name": "app",
    "imageUri": "654654388040.dkr.ecr.ap-northeast-1.amazonaws.com/dev-codepipeline-practice-app:2"
  }
]
```

`name` は ECS タスク定義のコンテナ名と一致させます。

## Deploy ステージ

`imagedefinitions.json` 自体は現行のECSタスク定義を参照しません。ECS Deploy Actionが設定されたECS Serviceから現行タスク定義を特定し、`name` が一致するコンテナのイメージだけを `imageUri` へ差し替えた新しいリビジョンを作成します。その後、ECS Fargate Serviceを新しいタスク定義へ更新し、タスクをローリング更新します。

初回の ECS Stack 作成時だけ手動 push 済みのタグ `1` を使用し、以降は Pipeline が生成した採番タグを使用します。

## CDK Stack 間の関係

Pipeline Stack は ECS Stack が公開する次のリソースを参照します。

- ECR リポジトリ: CodeBuild のpush先とIAM権限の付与に使用する。
- ECS Fargate Service: Deploy Actionの更新先に使用する。

Application CDK App では `ALB -> ECS -> Pipeline` の順に依存関係を設定しているため、初回デプロイでは ALB と ECS の作成後に Pipeline を作成します。

## 初回デプロイの前提

1. Network CDK App をデプロイし、VPC と ECR リポジトリを作成する。
2. アプリケーションイメージをタグ `1` で ECR へ手動 push する。
3. AWS CodeConnections を作成し、GitHub の認可を完了する。
4. Connection ARN を `CODEPIPELINE_CONNECTION_ARN` に設定する。
5. Application CDK App の全Stackをデプロイする。

```bash
cd /home/dev/backend/infra/application
npx cdk deploy --all
```

## 現在の対象外

現時点では最小構成での技術検証を目的とするため、次の機能は対象外です。

- Build ステージでの自動テスト
- 手動承認ステージ
- 本番環境への昇格フロー
- 厳密な欠番なしのイメージタグ採番
- Pipeline 通知
- 独自のデプロイ失敗判定やロールバック処理

## 実装上の注意

現在の Build コマンドはリポジトリルートの `Dockerfile` を参照する形式です。

```bash
docker build -t $IMAGE_REPO_NAME:$IMAGE_TAG .
```

本リポジトリの Dockerfile は `build/Dockerfile` に配置されているため、Pipeline 実行前に Build コマンドを次の形式へ合わせる必要があります。

```bash
docker build -f build/Dockerfile -t $IMAGE_REPO_NAME:$IMAGE_TAG .
```
