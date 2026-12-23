# dd-conf-gen の CI とリリース

PR と main への push ではテストと配布用ビルドの検査を行う。Linux バイナリを公開する処理は Release から開始する。

## 他リポジトリから起動するワークフロー

外部の定期処理は、対象リポジトリの Actions 書き込み権限で [release.yml](../../.github/workflows/release.yml) に workflow_dispatch を送る。ref は main である。起動時刻は呼び出し元で管理する。

| mode | 処理 |
| --- | --- |
| check | 前回の安定版からの差分を調べ、公開候補と理由を返す。公開ジョブは実行しない |
| weekly | 同じ条件で判定し、候補があればテストとビルドを経て次の patch を公開する。公開前に main が進んでいれば見送る |

呼び出し元は実行 ID から終了状態を確認し、成功した試行の成果物を取得する。成果物名は初回が release-result-1 であり、再実行時は末尾が試行番号になる。保存期間は 14 日間である。result.json に mode、sha、previous、version、decision、reason、url を記録する。candidate は公開候補を表す。公開完了は published と公開先の URL で確認する。

## リポジトリ内の CI

[CI](../../.github/workflows/test.yml) は pull_request、main への push、公開前の workflow_call で実行する。[Renovate](../../renovate.json) の更新 PR にも同じ必須チェック test を適用する。

| 検査 | 内容 |
| --- | --- |
| Go のテスト | 競合検出を有効にして全パッケージを検査し、テストの成功が 1 件以上あることを確認する |
| カバレッジ | coverage.out を Codecov に送る。送信の失敗だけでは CI を失敗にしない |
| 配布用ビルド | [GoReleaser の設定](../../.goreleaser.yml) でスナップショットを作る。GitHub Release への公開は行わない |

ローカルでの確認方法は [開発手順](../development.md) を参照する。

## リポジトリ内での呼び出しと公開

Release は moepig/release-workflows の共通ワークフローと、このリポジトリの CI を呼び出す。

1. [plan.yml](https://github.com/moepig/release-workflows/blob/main/.github/workflows/plan.yml) が履歴と PR を確認する。[配布への影響の判定](https://github.com/moepig/release-workflows/blob/main/impact.py) では Linux の amd64 と arm64 で選択される Go モジュールとツールチェーンを比較する。配布物に影響しなければ skipped、実装やビルド設定の変更を含めば manual になる。
2. 公開候補があり mode が check 以外なら Release が CI を呼び出す。成功後に [publish.yml](https://github.com/moepig/release-workflows/blob/main/.github/workflows/publish.yml) が候補版を指定してビルドし、[ファイルとチェックサム](https://github.com/moepig/release-workflows/blob/main/assets.py) を検証する。公開ジョブは受け取ったファイルを再検証し、contents の書き込み権限でタグと GitHub Release を作成する。

配布物は Linux 向けの実行ファイル 2 件と checksums.txt である。公開に失敗した場合は、[既存のタグ、下書き、添付ファイルの照合条件](https://github.com/moepig/release-workflows/blob/main/publish.py) を確認する。未完了の版は元の SHA と検証済みの配布物を使って手動で復旧する。

## 開発者が起動する場合

Actions の Release で main を選択する。check で事前確認できる。人が版を決める場合は全差分をレビューし、patch、minor、major のいずれかを指定する。これらの指定は Bot からは受け付けない。初版や特定の版は main の履歴上にあるテスト済みコミットに v で始まる新規バージョンタグを付けて push する。
