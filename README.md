# Event Counter - Kafka + Redis Architecture POC

Proof-of-concept to evaluate Kafka + Redis for high-throughput usage tracking. Built to test whether this architecture solves the problem of counting events for pay-as-you-go services with threshold-based limits. Intentionally minimal ? not production code.

## The Problem

When you have a globally distributed app with pay-as-you-go pricing, you need to:

- Track usage in real-time across multiple regions
- Handle massive write throughput from international customers  
- Keep accurate counts for threshold cutoffs
- Keep latency low for reads and writes
- Stay resilient when things break

Traditional single-database approaches hit bottlenecks:

- **Hot row contention** - All writes to the same user row create lock contention
- **Database locks** - Race conditions, deadlocks, and stale locks cause failures under load
- **Latency** - Synchronous DB writes add latency for international users
- **Throughput limits** - Transaction overhead caps write capacity
- **No buffering** - Lost events during outages

## Architecture

API writes to Kafka, Consumer reads from Kafka and updates Redis, API reads from Redis.

**Components:**
- **API**: Receives increment requests, writes events to Kafka
- **Kafka**: Buffers and stores all increment events
- **Consumer**: Processes events and updates Redis counters
- **Redis**: Fast reads of current usage counts

## Why This Works

### Kafka for Writes
- High throughput - append-only log structure handles massive write rates
- No locking - eliminates contention issues entirely
- Fault tolerant - events buffer if consumers are down
- Decoupled - API returns immediately, aggregation happens async

### Redis for Reads
- Fast - microsecond latency for threshold checks
- Simple - atomic `INCR` operations perfect for counters
- Can be replicated regionally for geographic distribution

### The Pattern
- Multiple consumers can process in parallel
- Consumer can crash and restart without data loss
- Clear separation of concerns

## Alternative: Distributed Database

Considered using a distributed DB (PostgreSQL with Citus, Cassandra) sharded by user ID.

**Pros:**
- Strong ACID consistency
- Simpler architecture
- Exact threshold enforcement

**Cons:**
- Synchronous writes add latency
- Lock contention on hot rows
- Deadlocks and stale locks cause failures
- No buffering - events lost if DB is down
- Lower write throughput

**Why not chosen:** For high-volume usage tracking, eventual consistency (seconds) is better than dealing with DB locks, contention, and lower throughput. Kafka gives better fault tolerance and scalability.

## Running

```bash
# Docker Compose
docker-compose up --build

# Local development
docker-compose up broker redis
go run cmd/api/main.go          # Terminal 1
go run cmd/consumer/main.go     # Terminal 2
```

**API:**
- `POST /usage/{userID}` - Increment counter
- `GET /usage/{userID}` - Get current count

## Tech Stack

Go 1.25.2, Apache Kafka, Redis 8.2.2, Chi router, Docker Compose
