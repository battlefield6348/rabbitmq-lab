# RabbitMQ x Golang 學習課程計畫

本課程旨在引導您從基礎到進階掌握 RabbitMQ 在 Go 語言中的應用模式。

---

## 基礎篇：核心模式實作

### Phase 1: Hello World (基礎 P/C)

- **目標**：實現最簡單的訊息傳遞。
- **任務**：
    1. 撰寫 `producer.go`：連線至 RabbitMQ，宣告一個 Queue，並發送一條 "Hello World" 訊息。
    2. 撰寫 `consumer.go`：連線至 RabbitMQ，監聽同一個 Queue 並列印收到的訊息。
- **驗收標準**：
  - [x] 成功建立連線與 Channel。
  - [x] Producer 發送後，可在 Management UI 看到 Queue 與訊息。
  - [x] Consumer 可正確接收並結束（或持續監聽）。

### Phase 2: Work Queues (任務分發)

- **目標**：處理耗時任務與可靠的分發機制。
- **任務**：
    1. 模擬耗時任務：讓 Consumer 收到訊息後根據訊息中的句點數量進行 `time.Sleep`（例如：`task...` 代表休眠 3 秒）。
    2. 實作 **Manual Ack**：關閉 Auto-Ack，確保在任務真正處理完畢後才回報給 RabbitMQ。
    3. 實作 **Persistence**：確保 Queue 宣告為 `durable`，且發送訊息時設定為 `Persistent`。
    4. 設定 **QoS (Prefetch count = 1)**：讓 RabbitMQ 在 Consumer 處理完前一筆任務前，不要發送新任務給它。
- **驗收標準**：
  - [x] **公平分發驗證**：啟動兩個 Consumer，觀察訊息是否按處理速度分配（慢的拿少，快的拿多）。
  - [x] **任務可靠性驗證**：在 Consumer 處理任務中途強行關閉它（例如 Ctrl+C），驗證該訊息是否會自動回到 Queue 並由另一個 Consumer 接手。

### Phase 3: Publish/Subscribe (廣播模式)

- **目標**：將同一筆訊息同時發送給多個不同的 Consumer。
- **任務**：
    1. 使用 **Fanout Exchange**。
    2. Consumer 端使用隨機命名的臨時 Queue（Exclusive Queue）。
- **驗收標準**：
  - [ ] 發送一筆訊息，多個 Consumer 應同時收到完全相同的內容。

### Phase 4: Routing (定向路由)

- **目標**：根據 Routing Key 過濾訊息。
- **任務**：
    1. 使用 **Direct Exchange**。
    2. 模擬日誌系統（Severity: info, warning, error）。
- **驗收標準**：
  - [ ] 特定 Consumer 只接收特定等級（如 error）的訊息。

### Phase 5: Topics (主題路由)

- **目標**：更彈性的多維度路由。
- **任務**：
    1. 使用 **Topic Exchange**。
    2. 使用 `*` (一個單字) 與 `#` (零個或多個單字) 的萬用字元。
- **驗收標準**：
  - [ ] 驗證符合 `stock.usd.#` 或 `*.orange.*` 等模式的訊息分發。

---

## 進階篇：可靠性與進階應用

### Phase 6: Reliable Delivery (可靠傳輸)

- **目標**：確保 Producer 發送成功且 Consumer 正確處理。
- **任務**：
    1. 實作 **Publisher Confirms** (Wait / Batch / Async)。
    2. 深入理解 Consumer 的手動 Ack (Manual Acknowledgment)。
- **驗收標準**：
  - [ ] 模擬連線中斷，驗證訊息補發機制。

### Phase 7: Dead Letter Exchanges (死信處理)

- **目標**：處理無法處理的訊息（失敗、過期、遭拒）。
- **任務**：
    1. 設定 Queue 的 `x-dead-letter-exchange`。
    2. 實作一個 DLX Consumer 來記錄或重試失敗的訊息。
- **驗收標準**：
  - [ ] 訊息被拒絕（Nack）且不重回隊列時，應進入死信隊列。

### Phase 8: Delayed Messages (延時隊列)

- **目標**：實現定時任務（例如：訂單 30 分鐘未支付自動取消）。
- **任務**：
    1. 方法 A：使用 TTL + DLX。
    2. 方法 B：使用 `rabbitmq-delayed-message-exchange` 插件。
- **驗收標準**：
  - [ ] 訊息在發送後，於指定的時間點才被 Consumer 接收。

### Phase 9: RPC (遠端程序呼叫)

- **目標**：實現 Request/Response 模式。
- **任務**：
    1. Client 發送請求並帶上 `reply_to` 與 `correlation_id`。
    2. Server 處理後回傳至指定 Queue。
- **驗收標準**：
  - [ ] Client 能夠正確收到對應的 Response。

### Phase 10: Performance Optimization (效能優化)

- **目標**：提升吞吐量。
- **任務**：
    1. 測試不同的 **Prefetch Count** 對效能的影響。
    2. 實作併發 Consumer。
- **驗收標準**：
  - [ ] 比較單線程與多線程處理訊息的速率差異。
