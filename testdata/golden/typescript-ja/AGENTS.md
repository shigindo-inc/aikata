---
project: samplekata
status: draft
version: 0.0.1
updated: 2026-05-21
audience: agent
---

# samplekata のエージェント指示書

## 1. プロジェクト概要

何を／なぜは [SPEC.md](./SPEC.md) を、技術構造は
[ARCHITECTURE.md](./ARCHITECTURE.md) を、用語は
[GLOSSARY.md](./GLOSSARY.md) を参照。

## 2. 作業を始める前に

次の順に読む（markdown が自動採番する — `1.` の重複は意図的）:

1. [README.md](./README.md) — 概要
1. **本ファイル (AGENTS.md)** — 運用ルール
1. [SPEC.md](./SPEC.md) — 要件
1. [ARCHITECTURE.md](./ARCHITECTURE.md) — 技術構造
1. [GLOSSARY.md](./GLOSSARY.md) — 用語
1. [`docs/stacks/typescript.md`](./docs/stacks/typescript.md) — スタック固有ルール
1. [`docs/tasks/current.md`](./docs/tasks/current.md) — 短期の作業状態

## 3. ナビゲーション

| 作業の種類 | まず読むファイル |
|---|---|
| 新規モジュール／エンドポイントの実装 | `SPEC.md`, `docs/stacks/typescript.md` |
| 公開 API の変更 | `SPEC.md`, `ARCHITECTURE.md`, 関連テスト |
| バグ修正 | `docs/tasks/current.md`, 関連テスト |
| 設計判断の記録 | `docs/adr/` に新規ファイル。書式は [ADR 0001](./docs/adr/0001-record-architecture-decisions.md) |
| 用語の更新 | `GLOSSARY.md` を更新後、旧表記を grep |
| 厄介な問題の調査 | まず `docs/troubleshooting.md` |

## 4. 厳守ルール

- **シークレットをコミットしない。** 代わりに `.env.example` のパターンを参照。
- **作業の開始時と終了時に [`docs/tasks/current.md`](./docs/tasks/current.md) を更新する。**
  更新する担当は 1 人（1 つのエージェント）に決める。単独の作業なら自分が担当。
  担当でない人は、更新してほしい内容を担当に伝える。
- **新規コードにはテストを追加する**: テストは `src/` と 1:1 で配置。
  `docs/stacks/typescript.md` に記載のテストランナー（vitest / jest）
  を作業完了の宣言前に実行する。
- **型チェックを通す**（`tsc --noEmit` または同等）。エラー 0 が基準。
- **lint を警告 0 で通す**（`eslint .` または同等）。
- **`any` を使わない**。やむを得ない場合はインラインコメントで理由を述べる。
  `unknown` を優先し、narrowing で絞る。
- **[Conventional Commits](https://www.conventionalcommits.org/) を使う** —
  種別: feat, fix, docs, style, refactor, test, chore, perf, ci, build。
- **コミットに AI 署名を入れない** — ツールではなく変更を記述する。
- **設計判断は [`docs/adr/`](./docs/adr/) に ADR として記録する** —
  書式は [ADR 0001](./docs/adr/0001-record-architecture-decisions.md) に従う。
- **新しいドメイン用語が出てきたら [GLOSSARY.md](./GLOSSARY.md) を更新する。**

## 5. コンテキストの置き場所

次の置き場所を混同しないでください。

| 置き場所 | 寿命 | 用途 |
|---|---|---|
| `AGENTS.md` | 長期・不変 | 常に守るルール |
| `docs/tasks/current.md` | 短期・書き換え可 | 現在進行中の作業状態 |
| `docs/adr/` | 永続 | 設計判断とその理由 |

`docs/tasks/current.md` をバックログやタスク履歴として使わないでください。
引き継ぎ前に、永続化すべき情報は適切な置き場所へ移します。

`Accepted` の ADR は決定の記録で、コードがその通りになっているとは限りません。
食い違っていたら、後の ADR と未完了の作業を探します。それでも説明がつかなければ、
コードを直すか新しい ADR を書く前に、メンテナーに確認します。

## 6. 詰まったとき

優先順位は次のとおり:

1. [`docs/troubleshooting.md`](./docs/troubleshooting.md) を確認 — 既知である可能性が高い。
2. [`docs/adr/`](./docs/adr/) で過去の設計判断を確認。
3. [`docs/stacks/typescript.md`](./docs/stacks/typescript.md) でスタック固有のガイダンスを確認。
4. メンテナーに質問し、メンテナーの目に入る場所に書き残す。
   アーキテクチャ上の重要点を黙って推測しない。
