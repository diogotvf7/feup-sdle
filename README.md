# Distributed Shopping List

A decentralized, highly available shopping list manager written in Go. The architecture is heavily inspired by the Amazon DynamoDB paper, featuring masterless replication, tunable quorums, and state-based convergence to remain partition-tolerant.  

## Technical Architecture

### 1. Masterless Replication & Quorums

Data is replicated across a cluster using an adjustable quorum strategy to balance consistency and performance:

- Configured Quorums: The cluster utilizes a replication factor of $N=3$, a write quorum of $W=2$ (ensuring consistency through majority), and a highly available read quorum of $R=1$ or $R=2$.  
- Hinted Handoff: When a primary replica node cannot be reached during a write operation, the coordinator delivers the data to a fallback node inside the Unpreferred List. This node wraps the data in a hinted container tracking the target node's identity (Hint: port). A background thread (checkForHintedShoppingLists) polls regularly to hand the state back once the recovered node returns online.  
- Read Repair: Read operations query multiple replicas. The coordinator merges the collected responses along with the client's version, resolves concurrent updates, and writes the latest unified state back to out-of-date replicas.  

### 2. Conflict-Free Replicated Data Types (CRDTs)

To bypass central coordination or locks during normal mutations, updates leverage state-based CRDT compositions:

- Causal AWSet (Add-Wins Set): The shopping list structure itself operates as an Add-Wins Observed-Remove Set. It tracks item mutations safely across concurrent network edges by ensuring additions take precedence if operations occur simultaneously.  
- Causal Context (CC): Concurrent history is tracked explicitly using an array of Dot objects (mapping node identifiers to discrete version sequences). This context dictates whether an item was explicitly removed or simply missing during state synchronization mappings (Merge).  
- PN-Counter: Quantities for products inside items are bound within a Positive-Negative Counter. This structures independent growth/shrink vectors (Positive and Negative G-Counters) per storage replica, gracefully handling concurrent increment and decrement mutations.  

### 3. Consistent Hashing

Partitioning and key placement are dictated by a centralized virtual Hash Ring paradigm:  

- A cryptographic SHA-256 hash maps the Shopping List ID to its corresponding coordinate position on the virtual ring structure.
- Walking clockwise from this hashed value identifies the Preference List—the $N$ storage nodes designated to hold copies of that particular shopping list partition.  

### 4. ZeroMQ Proxy Topology

Instead of forcing the client to map individual cluster nodes, the architecture decouples system layers using an enterprise messaging tier over ZeroMQ (ØMQ):  

- Stateless Proxies: Deployed as independent routing intermediaries managing an inner ROUTER/DEALER configuration pattern. The client targets a single proxy, which offloads and balances concurrent work asynchronously across the cluster back-end.  
- High Availability Intermediaries: Clients connect randomly to an available proxy gateway upon setup. The proxy cluster continually broadcasts active heartbeats via a dedicated PUB/SUB line. If an assigned proxy heartbeat drops out, the client automatically catches the timeout and reroutes context seamlessly to a fallback online gateway—eliminating a single point of failure.  

### 5. Membership, Gossip & Re-balancing

- Anti-Entropy Protocol: Storage nodes continuously broadcast cluster configuration states using a decentralized epidemic gossip layer. Every 10 seconds, a node checks for anomalies and propagates its view of active Hash Ring configurations to a subset of randomized neighbors (governed by a configurable fanout factor).  
- Ring Re-balancing: When nodes join or exit the Hash Ring, the data cluster kicks off a re-balancing sequence. To guarantee absolute database sanity without introducing complex distributed barriers, reads and writes are blocked strictly inside the changing ring segments until data partition distribution layout migration resolves successfully.  

### 6. Persistence Storage Layer

- Every storage node hosts an independent, lightweight SQLite database file instance.  
- To fit the distributed model seamlessly, tables store items cleanly as structured key-value maps inside a simple Cart schema:

```sql
CREATE TABLE Cart (
    key TEXT PRIMARY KEY UNIQUE,
    value BLOB
);
```

## Repository Overview

```Plaintext
├── src/
│   ├── client/          # CLI interface and configuration scripts
│   ├── controller/      # High-level state processing routines (Client/Server)
│   ├── crdts/           # CRDT building blocks (AWSet, CC, PNCounter)
│   ├── database/        # Local SQLite interaction wrappers & base schema.sql
│   ├── router/          # ZMQ proxy routers and heartbeat telemetry lines
│   ├── server/          # Hash ring coordinate mapping and storage structures
│   └── utils/           # Serialization buffers, string hashing, configurations
├── Makefile             # Automation shortcuts for building, running, and cleaning
└── config.json          # Network cluster mapping for storage nodes and proxy routers
```

## Quick Start

### Runtime Operations

Fire Up the Complete Infrastructure Suite:

```bash
make start (start every service)
make start_servers (only start the servers)
make start_clients (only start the clients)
make start_routers (only start the routers)
```

(Orchestrates and opens standard terminal tabs spinning up the server ring, proxy gateways, and running clients simultaneously).

Run Storage Node Protocol Testing Matrix:

```bash
make gossip
```

(Launches an isolated terminal workspace initializing storage servers running mutual anti-entropy protocol updates).

Reset Storage Nodes Back to Clean Environments:

```bash
make clean_db
```

(Wipes out all active .db state files across local and server data directories).

### Supported Interface Commands

The command line application maps out standard terminal operations:

- **Notes <name>** – Initialize an isolated shopping list boundary.
- **join_list <id> <name>** – Bind a remote list locally via an identity share token.
- **get_my_lists** – Fetch a registry overview of tracked shopping profiles.
- **get_list_info <list_name>** – Request detailed item entries and volumes.
- **add_product <list_name> <product> <quantity>** – Append a new entry to a tracked list.
- **increment_prod_quantity <list_name> <product_name> <quantity>** – Add volume.
- **decrement_prod_quantity <list_name> <product_name> <quantity>** – Lower volume.
- **delete_product <list_name> <product_name>** – Fully purge an item out of a selected context.
