```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant OS as Order Service (API)
    participant DB as DB (orders + outbox)
    participant OR as Outbox Relay/Publisher
    participant K as Kafka (orders-topic)
    participant CS as Consumer Service (OrderProcessor)
    participant IDS as Idempotency Store (processed_event)
    participant DLQ as Kafka (orders-dlq-topic)
    participant WR as DLQ Reprocess Worker

    %% --- Produce path: Order + Outbox ---
    C->>OS: POST /orders (payload)
    OS->>DB: BEGIN TX
    OS->>DB: INSERT orders(...)
    OS->>DB: INSERT outbox(event_id, agg_id, type, payload, status='PENDING')
    DB-->>OS: COMMIT
    OS-->>C: 201 Created (order_id)

    %% --- Outbox relay publishes ---
    loop every N ms
      OR->>DB: SELECT * FROM outbox WHERE status='PENDING' FOR UPDATE SKIP LOCKED LIMIT N
      alt ada record
        OR->>K: Produce(event) to orders-topic (acks=all)
        K-->>OR: ack (offset, partition)
        OR->>DB: UPDATE outbox SET status='SENT', sent_at=now(), offset=?, partition=?
      else tidak ada
        OR-->>OR: sleep(short)
      end
    end

    %% --- Consume path dengan idempotency & retry ---
    K-->>CS: Poll records (event)
    CS->>IDS: EXISTS(event_id)?
    alt sudah pernah diproses
      IDS-->>CS: YES
      CS-->>K: commit offset (skip)
    else belum diproses
      IDS-->>CS: NO
      CS->>CS: process(event)  // bisnis: update read-model, call service lain, dsb.
      alt proses OK
        CS->>IDS: INSERT(event_id, processed_at, checksum)
        CS-->>K: commit offset
      else proses GAGAL
        CS->>CS: retry with backoff (1..3)
        alt retry ke-1/2/3 gagal
          CS-->>K: do not commit (same record re-delivered sesuai config)
          Note over CS,K: Implement internal attempt counter via headers/IDS
        else setelah 3x gagal
          CS->>K: Produce to orders-dlq-topic (copy payload + headers[retries=3,err=...])
          CS-->>K: commit offset (untuk event asli)
        end
      end
    end

    %% --- DLQ Reprocess Worker ---
    loop scheduled/streaming
      DLQ-->>WR: Poll dlq-record
      WR->>WR: diagnose/fix (mapping, fallback, enrich, call dependency)
      alt reprocess OK
        WR->>K: Produce back to orders-topic (headers[reprocessed=true,dlq_event_id])
        WR-->>DLQ: acknowledge (commit offset)
      else tetap gagal
        WR->>DLQ: Requeue or park (move to orders-dlq-park / notify ops)
      end
    end
```
