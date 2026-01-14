# Redigo

Redigo is a **Redis-inspired database** built from **first principles** as a learning project.  
It explores how an in-memory database works by implementing core Redis concepts and behaviors.

---

<img width="1345" height="514" alt="Screenshot 2026-01-14 225136" src="https://github.com/user-attachments/assets/afecb1d9-56a9-4d3b-b4f0-1785d60a309d" />


## What Redigo Focuses On

- TCP networking
- RESP protocol parsing
- In-memory data storage
- Basic persistence mechanisms
- Simple eviction strategies
- Concurrency (handling multiple client connections)

Redigo is suitable for students and backend learners interested in building systems software and understanding database internals.

---

## RESP Protocol Implementation

Redigo implements a subset of the **Redis Serialization Protocol (RESP)**, allowing Redis-compatible clients to interact with the server.

- **Serialization**  
  Converts internal values (strings, integers, arrays, and errors) into RESP-formatted responses.

- **Deserialization**  
  Parses incoming TCP byte streams into structured commands executable by the engine.

---

## Supported Commands

The following Redis-style commands are implemented:

| Command   | Description |
|----------|------------|
| `GET`     | Retrieve the value of a key |
| `SET`     | Set the value of a key |
| `DELETE`  | Remove a key |
| `EXISTS`  | Check if a key exists |
| `KEYS`    | List keys matching a pattern |
| `EXPIRE`  | Set a TTL (in seconds) on a key |
| `TTL`     | Get remaining TTL of a key |
| `AUTH`    | Authenticate using a password |
| `MULTI`   | Start a transaction |
| `EXEC`    | Execute queued transaction commands |
| `DISCARD` | Cancel a transaction |

---

## Concurrency Model

- Each client connection is handled concurrently.
- Commands from multiple clients can be processed in parallel.
- Shared in-memory state is protected using synchronization primitives.

---

## Memory Management & Eviction

When the configured memory limit is reached, Redigo applies eviction strategies:

| Strategy         | Description |
|------------------|------------|
| `allkeys-lru`    | Evicts the least recently accessed keys |
| `allkeys-random` | Evicts keys randomly |

---

## Persistence

Redigo includes persistence mechanisms inspired by Redis:

- **Append-Only File (AOF)** for logging write operations
- **RDB-style snapshots** at configurable intervals

---

## Configuration

Redigo is configured using a `config.yml` file:

```yaml
data:
  dir: ./data

aof:
  appendonly: yes
  appendfilename: "appendonly.aof"
  appendfsync: everysec

rdb:
  save:
    - seconds: 900
      changes: 1
  dbfilename: dump.rdb

auth:
  requirepass: "secret"

memory:
  maxmemory: 104857600
  maxmemory-policy: allkeys-lru
  maxmemory-samples: 5
