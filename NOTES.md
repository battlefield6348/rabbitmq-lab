# RabbitMQ x Golang 學習筆記

本文件紀錄在實作過程中遇到的問題與核心概念，作為開發參考。

---

## 🟢 Phase 1: Hello World

### 1. 連線階層架構 (Hierarchy)
- **Connection (連線)**：實體的 TCP 連線，負責程式與 RabbitMQ Server 的通訊。
- **Channel (通道)**：建立在 Connection 之上的虛擬連線。
    - **Multiplexing**：多個 Channel 共用一個 Connection，節省 TCP 建立與釋放的資源開銷。
    - **注意**：在 Go 中，建議每個 Goroutine 使用獨立的 Channel，因為 Channel 不是 Thread-safe 的。

### 2. Queue 宣告機制 (`QueueDeclare`)
- **等冪性 (Idempotent)**：
    - 如果 Queue 不存在，則建立。
    - 如果 Queue 已存在，則檢查參數。參數一致則成功，不一致則報錯 (406 Precondition Failed)。
- **自動化最佳實踐**：建議在程式碼中進行宣告，而不是手動在 Web UI 建立，這能提供環境自癒能力與基礎設施即代碼 (IaC) 的優勢。

### 3. 預設交換機 (Default Exchange / Nameless Exchange)
- **行為**：當 `Publish` 的 Exchange 參數傳入空字串 `""` 時，會觸發此機制。
- **機制**：這是一個隱形的 Direct Exchange，會自動將所有 Queue 以其「名稱」作為 Routing Key 進行綁定。
- **流程**：`Producer` -> `Default Exchange` -> (Routing Key == Queue Name) -> `Queue`。

### 4. 開發權責
- **Producer & Consumer**：雙方都應該建立自己的 Connection/Channel 並執行 `QueueDeclare`。
- **原因**：為了確保無論哪一方先啟動，目標 Queue 都已經存在，避免訊息遺失或程式報錯。

---

## 🟡 Phase 2: Work Queues (待紀錄)
- [ ] 訊息持久化 (Message Durability)
- [ ] 消費者確認機制 (Message Acknowledgment)
- [ ] 公平分發 (Fair Dispatch / Prefetch Count)
