# CodePipeline 設計

本書は `dev` 環境のアプリケーションをECS Fargateへ継続デプロイするCodePipelineの設計をまとめた文書です。デプロイにはCodeDeployが制御するECS Blue/Green方式を使用します。

## 目的

GitHubの`develop`ブランチへの変更を起点にDockerイメージをビルドしてECRへpushし、Blue/Green方式でECS Fargate Serviceへ自動デプロイします。

## 全体構成

Pipeline は `Source`、`Build`、`Deploy` の 3 ステージで構成します。

```text
GitHub develop ブランチ
        |
        v
Source: CodeConnections
        |
        | SourceOutput（ソースコード、appspec.yaml）
        v
Build: CodeBuild
        |
        | BuildOutput（taskdef.json、imageDetail.json）
        v
Deploy: CodeDeploy ECS Deploy Action
        |
        v
CodeDeploy
        |
        | Green Task Setを作成してトラフィックを切り替え
        v
ECS Fargate Service + ALB
```

| 項目 | 値 |
| --- | --- |
| Pipeline 名 | `dev-codepipeline-practice-pipeline` |
| GitHub リポジトリ | `shrimptails-f/codepipeline_practice` |
| 対象ブランチ | `develop` |
| ECR リポジトリ | `dev-codepipeline-practice-app` |
| ECS コンテナ名 | `app` |
| ECS Deployment Controller | `CODE_DEPLOY` |
| CodeDeploy Deployment Config | `CodeDeployDefault.ECSAllAtOnce` |

## Source ステージ

AWS CodeConnectionsを使用してGitHubリポジトリへ接続します。`develop`ブランチの変更を検知するとPipelineを起動し、取得したソースコードを`SourceOutput`としてBuildステージへ渡します。

`SourceOutput`はDeployステージにも渡されます。CodeDeploy ECS Deploy Actionは、リポジトリルートの`appspec.yaml`をこのArtifactから読み込みます。ローカルにファイルがあるだけではPipelineから参照できないため、`appspec.yaml`を対象ブランチへcommitしてpushしておく必要があります。

Connection は事前に AWS コンソールで作成し、GitHub で認可を完了して `Available` の状態にします。デプロイ時は Connection ARN を環境変数で CDK へ渡します。

```bash
export CODEPIPELINE_CONNECTION_ARN='<Connection ARN>'
```

## Build ステージ

CodeBuild の `LinuxBuildImage.STANDARD_7_0` を使用します。Docker イメージをビルドするため、Build 環境では privileged mode を有効にします。

処理内容は次のとおりです。

1. ECRへログインする。
2. CodeBuildのBuild NumberからECRのイメージタグを生成する。
3. ECS Serviceから現在稼働中のTask Definition ARNを取得する。
4. Task Definitionを取得し、`taskdef.json`を生成する。
5. Dockerイメージをビルドする。
6. 採番タグを付与してECRへpushする。
7. デプロイ対象のイメージURIを記載した`imageDetail.json`を生成する。

CodeBuildプロジェクトには対象ECRリポジトリへのpull/push権限に加え、`ecs:DescribeServices`と`ecs:DescribeTaskDefinition`を付与します。

### イメージタグ

Pipelineが生成するタグはCodeBuildのBuild Numberに`1`を加算します。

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

### 現在のTask Definitionの取得

Dockerイメージ以外の設定を引き継ぐため、BuildステージはECS Serviceが現在使用しているTask Definitionを取得します。

取得したJSONから、Task Definitionの再登録時に指定できない次のメタ情報を削除します。

- `taskDefinitionArn`
- `revision`
- `status`
- `requiresAttributes`
- `compatibilities`
- `registeredAt`
- `registeredBy`

さらに、コンテナ名`app`の`image`を`<IMAGE1_NAME>`へ置き換えて`taskdef.json`を生成します。CodeDeploy ECS Deploy Actionがこのプレースホルダーを新しいイメージURIへ置換します。

### Build成果物

Buildステージは次の2ファイルを`BuildOutput`としてDeployステージへ渡します。

```text
BuildOutput
|-- taskdef.json
`-- imageDetail.json
```

`imageDetail.json`は次の形式です。

```json
{
  "ImageURI": "654654388040.dkr.ecr.ap-northeast-1.amazonaws.com/dev-codepipeline-practice-app:2"
}
```

Dockerイメージ本体はECRへ保存されます。Pipeline ArtifactにはDockerイメージ本体ではなく、Task Definition templateとデプロイ対象のイメージURIだけを含めます。

## Deploy ステージ

Deployステージは`CodeDeployEcsDeployAction`を使用します。Deploy Actionには次の入力を渡します。

- Task Definition template: `BuildOutput/taskdef.json`
- AppSpec: `SourceOutput/appspec.yaml`
- Image details: `BuildOutput/imageDetail.json`

Deploy Actionは`taskdef.json`の`<IMAGE1_NAME>`を`imageDetail.json`の`ImageURI`へ置換し、新しいTask Definition revisionを登録します。その後、CodeDeployがGreen Task Setを作成します。

Green側がALBのヘルスチェックに合格すると、CodeDeployがProduction Listenerの転送先をBlue Target GroupからGreen Target Groupへ切り替えます。検証時間を短縮するため、切り替え完了後の旧Blue Task Set終了待機時間は0分にしています。

Deployment Groupでは、デプロイ失敗時と手動停止時の自動ロールバックを有効にしています。CloudWatch Alarmはまだ関連付けていないため、Alarmによるロールバックは行いません。

## ALBとECSのBlue/Green構成

ALBにはProduction Listenerと2つのTarget Groupを設定します。

```text
ALB Production Listener :80
        |
        +-- Blue Target Group
        `-- Green Target Group
```

ECS ServiceのDeployment Controllerは`CODE_DEPLOY`です。Service作成時はBlue Target Groupへ関連付け、Green Target GroupはCodeDeploy Deployment Groupへ設定します。Test Listenerは使用しません。

トラフィック移行方式は`CodeDeployDefault.ECSAllAtOnce`です。Green Task Setが正常になったあと、Production Trafficを一度にGreenへ切り替えます。

## CDK Stack 間の関係

Pipeline StackはECS StackとALB Stackが公開する次のリソースを参照します。

- ECRリポジトリ: CodeBuildのpush先とIAM権限の付与に使用する。
- ECS ClusterとFargate Service: Build時のTask Definition取得とCodeDeploy Deployment Groupに使用する。
- ALB Listenerと2つのTarget Group: CodeDeployのトラフィック切り替えに使用する。

Application CDK Appでは`ALB -> ECS -> Pipeline`の順に依存関係を設定しているため、初回デプロイではALBとECSの作成後にPipelineとCodeDeploy Deployment Groupを作成します。

## 初回デプロイの前提

1. Network CDK App をデプロイし、VPC と ECR リポジトリを作成する。
2. `BootstrapImageTag`に指定したアプリケーションイメージをECRへ手動pushする。
3. AWS CodeConnections を作成し、GitHub の認可を完了する。
4. Connection ARN を `CODEPIPELINE_CONNECTION_ARN` に設定する。
5. `appspec.yaml`を対象のGitHubブランチへcommitしてpushする。
6. Application CDK Appの全Stackをデプロイする。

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
- Test Listener
- Lambda Lifecycle Hook
- CloudWatch Alarmによるロールバック
- Canary／Linear Traffic Shift

## Dockerfile

Dockerfile は `build/Dockerfile` に配置しているため、Build コマンドでファイルパスを明示します。

```bash
docker build -f build/Dockerfile -t $IMAGE_REPO_NAME:$IMAGE_TAG .
```
