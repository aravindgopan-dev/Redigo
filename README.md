# Real-Time Database Implementation

This project is a high-performance, real-time database implementation compatible with Redis. It is designed to handle high-throughput workloads with data durability and configurable memory management.

## RESP Protocol Implementation
The system implements the **Redis Serialization Protocol (RESP)** to ensure compatibility with standard Redis clients.

- **Serialization**: Converts internal data structures (Strings, Integers, Arrays, Errors) into the RESP format for network transmission.
- **Deserialization**: Parses incoming TCP byte streams into structured commands that the engine can execute.

## Commands

The following table lists the implemented commands and their functions:

| Command   | Description                                                                 |
| :-------- | :-------------------------------------------------------------------------- |
| `GET`     | Get the value of a key.                                                     |
| `SET`     | Set the string value of a key.                                              |
| `DELETE`  | Delete a key.                                                               |
| `EXISTS`  | Determine if a key exists.                                                  |
| `KEYS`    | Find all keys matching the given pattern.                                   |
| `EXPIRE`  | Set a key's time to live in seconds.                                        |
| `TTL`     | Get the time to live for a key.                                             |
| `AUTH`    | Authenticate to the server.                                                 |
| `MULTI`   | Mark the start of a transaction block.                                      |
| `EXEC`    | Execute all commands issued after MULTI.                                    |
| `DISCARD` | Discard all commands issued after MULTI.                                    |

## Eviction Strategies

When `maxmemory` is reached, the system employs the following eviction strategies to free up space:

| Strategy         | Description                                                          |
| :--------------- | :------------------------------------------------------------------- |
| `allkeys-lru`    | Evicts the **Least Recently Used** keys first. Best for caching.     |
| `allkeys-random` | Evicts keys **randomly**. fast and low overhead.                     |

## Configuration Structure

The system is configured via a `config.yml` file. Below is the configuration structure:

```yaml
data:
  dir: ./data            # Directory for storing data files

aof:
  appendonly: yes        # Enable Append-Only File persistence
  appendfilename: "appendonly.aof"
  appendfsync: everysec  # Fsync policy

rdb:
  save:                  # Snapshotting configuration
    - seconds: 900
      changes: 1
  dbfilename: dump.rdb

auth:
  requirepass: "secret"  # Password for AUTH command

memory:
  maxmemory: 104857600       # Max memory in bytes
  maxmemory-policy: allkeys-lru # Eviction policy
  maxmemory-samples: 5       # Sample size for approximations
```
