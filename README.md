# RabbitMQ 練習

## 啟動 Lab

`docker compose up -d`

- 帳號: root
- 密碼: root

開啟: http://localhost:15672

## 基本角色

- Producer：發送訊息的人
- Exchange：收訊息、根據規則轉送
- Queue：存訊息的地方（先進先出）
- Consumer：拿訊息的人

## 架構理解

```mermaid
flowchart LR
    subgraph Producer["Producer (寄信人)"]
        P1["Producer A"]
        P2["Producer B"]
    end

    subgraph Rabbit["RabbitMQ Broker (郵局系統)"]
        EX["Exchange (分信中心)"]
        Q1["Queue (信箱1)"]
        Q2["Queue (信箱2)"]
    end

    subgraph Consumer["Consumer (收信人/處理人)"]
        C1["Consumer A (打開信箱1的人)"]
        C2["Consumer B (打開信箱2的人)"]
    end

    P1 -->|發送訊息| EX
    P2 -->|發送訊息| EX
    EX -->|投遞訊息| Q1
    EX -->|投遞訊息| Q2
    Q1 -->|訊息交給| C1
    Q2 -->|訊息交給| C2
```
