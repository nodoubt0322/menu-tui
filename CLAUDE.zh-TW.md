# Agent Instructions

## Codex 模型路由

預設：

- 使用 `gpt-5.5` 作為主協調者，負責規劃、架構、除錯決策、實作 ownership、驗證策略與最終 review。

只有在明確要求時才使用 Spark：

- 使用 `spark_scout` 做 read-only 的模糊程式路徑定位、影響檔案探索與證據蒐集。不要為了單次 `rg` 關鍵字、檔名或 symbol 搜尋使用它。
- 當希望 Spark 先產生大部分 diff，再交給 `gpt-5.5` review 時，使用 `spark_writer` 做有明確範圍的實作。
- 若已有可信來源內容，Spark 可用於 output-heavy、低風險的摘要、翻譯、release notes 與文件草稿。

Spark 約束：

- `spark_scout` 必須維持 read-only。
- `spark_writer` 可以針對明確要求且範圍受控的變更編輯檔案，但它的修改在 `gpt-5.5` review 前都只是 provisional。
- 對於風險較高或複雜度較高的變更，必須先由 `gpt-5.5` 定義或核准預期契約，再交給 `spark_writer` 實作。
- 在本專案中，通用的較高風險分類包含 command execution semantics、shell parsing 與 `shell: true` behavior、argv safety、confirm prompts、placeholder interpolation、config schema and validation、config file writes、path expansion、Bubble Tea model/update flow、terminal input handling、theme persistence、public YAML contract、production dependencies、architecture-level changes，以及大範圍跨 package refactors。
- Spark 不得對 architecture、security、public contracts、data persistence、identity、authorization、shared state、root cause、verification、commit-readiness 或 release-readiness 做最終決策。
- 如果約定範圍不清楚、diff 擴大到超出原請求、測試失敗原因不明，或實作過程出現尚未核准的設計選擇，Spark 必須停止並把控制權交回 `gpt-5.5`。

品質門檻：

- 任何會影響實作的 Spark output，在 commit 或宣告完成前，都必須由主 `gpt-5.5` thread review。
- `spark_writer` 編輯檔案後，`gpt-5.5` 必須 review 產生的 `git diff`、做必要修正，並執行合適的驗證指令。

## 專案概述

Go Bubble Tea terminal command launcher，以 YAML 設定。

## 開發約定

- code 變更後使用 `go test ./...` 驗證。
- CLI build 行為變更時使用 `go build ./cmd/menu`。
- 除非任務明確要求變更，否則保留 `README.md` 記載的 YAML config contract。
- 將 command execution、shell handling 與 config writes 視為高風險行為。
