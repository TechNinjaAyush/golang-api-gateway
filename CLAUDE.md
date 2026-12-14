# CLAUDE.md

# AI Inference Platform

## 1. Project Overview

This project is a **production-oriented AI Inference Platform written primarily in Go**.

The goal is to build a simplified version of the infrastructure that sits between AI applications/users and LLM inference engines such as **vLLM**.

The platform will provide:

- API Gateway
- Authentication and authorization
- Request validation
- Rate limiting
- Conversation/session management
- Model selection
- Model routing
- Worker registration
- Worker health monitoring
- Worker heartbeats
- Job scheduling
- Request queues
- Backpressure
- Load balancing
- Retry handling
- Failure detection
- vLLM integration
- LLM streaming
- Model-aware routing
- GPU-aware routing
- Session-aware routing
- KV-cache-aware routing concepts
- Persistent conversation history
- Context management
- Observability
- Metrics
- Distributed tracing
- Logging
- Kubernetes deployment
- GPU worker support
- Performance optimization
- Reliability engineering

The project is also a **long-term learning project**.

The primary objective is not simply to make an AI application.

The objective is to develop strong practical knowledge of:

```text
Advanced Go
     +
Backend Engineering
     +
Concurrency
     +
Distributed Systems
     +
AI Infrastructure
     +
LLM Inference
     +
Kubernetes
     +
Cloud Infrastructure
     +
SRE
     +
Performance Engineering
```

---

# 2. What This Platform Does

At a high level:

```text
User / Application
        |
        v
+----------------------+
|    Go API Gateway    |
+----------+-----------+
           |
           v
+----------------------+
|  Request Validation  |
|  Authentication      |
|  Rate Limiting       |
|  Session Management  |
+----------+-----------+
           |
           v
+----------------------+
|   Model Scheduler    |
|     / Router         |
+----------+-----------+
           |
       +---+---+---+
       |       |       |
       v       v       v
    Worker  Worker  Worker
      1       2       3
       |       |       |
       +-------+-------+
               |
               v
             vLLM
               |
               v
              GPU
               |
               v
              LLM
```

The user does not need to know which inference worker is running the requested model.

The platform decides where the request should go.

---

# 3. Example Request Flow

A request might look like:

```text
Client
  |
  | POST /v1/chat/completions
  v
Go Gateway
  |
  +-- Authenticate
  |
  +-- Validate request
  |
  +-- Check rate limit
  |
  +-- Load conversation
  |
  +-- Build context
  |
  +-- Select model
  |
  +-- Select worker
  |
  v
Scheduler
  |
  v
vLLM Worker
  |
  v
GPU
  |
  v
LLM
  |
  v
Response
  |
  v
Client
```

The gateway should remain independent from the actual model execution.

---

# 4. Why This Project Exists

This project is designed to answer practical infrastructure questions.

Examples:

### How does an LLM request reach a GPU?

```text
Client
 → Gateway
 → Scheduler
 → Worker
 → vLLM
 → GPU
```

### How does the platform know which worker to use?

The scheduler can consider:

- requested model
- worker health
- queue length
- latency
- GPU utilization
- GPU memory
- model availability
- worker capacity
- session affinity

### What happens when a worker dies?

```text
Worker
  ↓
Stops heartbeat
  ↓
Registry detects timeout
  ↓
Worker marked unhealthy
  ↓
Scheduler stops routing requests
  ↓
Jobs may be retried
  ↓
Another worker handles them
```

### What happens when the user changes models?

```text
Conversation
    |
    +---- Llama
    |
    +---- Qwen
    |
    +---- Mistral
```

The conversation remains intact because conversation history is stored independently of the model.

---

# 5. Main Components

## 5.1 Go API Gateway

The gateway is the main entry point.

Responsibilities:

- HTTP API
- authentication
- authorization
- request validation
- rate limiting
- request IDs
- conversation IDs
- streaming
- routing requests to the scheduler
- observability

The gateway should NOT perform LLM inference.

---

# 5.2 Scheduler

The scheduler decides:

> Which worker should process this request?

Initially:

```text
Round Robin
```

Then progressively:

```text
Round Robin
    ↓
Least Queue
    ↓
Health-aware
    ↓
Model-aware
    ↓
Latency-aware
    ↓
GPU-aware
    ↓
Session-aware
    ↓
KV-cache-aware concepts
```

The scheduler is one of the most important parts of the project.

---

# 5.3 Worker Registry

The registry keeps track of inference workers.

Example:

```go
type Worker struct {
    ID            string
    Address       string
    Model         string
    Status        string
    QueueLength   int
    GPUUsage      float64
    GPUMemory     float64
    LastHeartbeat time.Time
}
```

Example state:

```text
Worker  Model   GPU    Queue   Status

w1      Llama   40%    2       healthy
w2      Llama   80%    8       healthy
w3      Qwen    20%    1       healthy
```

---

# 5.4 Worker Heartbeats

Workers periodically report that they are alive.

```text
Worker
   |
   | heartbeat
   v
Registry
```

If a worker stops responding:

```text
heartbeat timeout
       |
       v
mark unhealthy
       |
       v
stop routing requests
```

---

# 5.5 Job Queue

Requests may enter a bounded queue before execution.

```text
Request
   |
   v
Queue
   |
   v
Scheduler
   |
   v
Worker
```

The queue should support:

- bounded capacity
- cancellation
- timeout
- priorities
- retries
- backpressure

Never allow an unbounded queue to grow indefinitely.

---

# 5.6 Inference Engine

Use an interface:

```go
type InferenceEngine interface {
    Generate(ctx context.Context, req Request) (*Response, error)
}
```

Possible implementations:

```text
MockEngine
VLLMEngine
```

During development:

```text
Gateway
   ↓
MockEngine
```

Later:

```text
Gateway
   ↓
VLLMEngine
   ↓
vLLM
   ↓
GPU
```

This allows development without requiring a GPU.

---

# 5.7 vLLM

vLLM is the actual inference engine.

It is responsible for:

- loading model weights
- tokenization
- inference
- GPU execution
- KV cache
- batching
- token generation
- streaming

The Go platform should not try to replace vLLM.

The relationship is:

```text
Go Platform = Control / Routing / Scheduling

vLLM = Inference Engine

GPU = Compute
```

---

# 6. Conversation System

Users can create persistent conversations.

Example:

```text
Conversation ID: abc123

User:
Explain Kubernetes.

Assistant:
Kubernetes is...

User:
What is a Pod?

Assistant:
A Pod is...
```

The conversation is stored independently of the model.

---

# 7. Model Switching

A user should be able to switch:

```text
Llama
  ↓
Qwen
  ↓
Mistral
```

without losing their conversation.

Example:

```text
Conversation A

Message 1 → Llama
Message 2 → Llama
Message 3 → Qwen
Message 4 → Qwen
Message 5 → Mistral
```

Each message may record the model used to generate it.

The conversation itself should not belong to a single worker or model.

---

# 8. Context Management

The model does not automatically know previous conversations.

The platform must construct the context.

Conceptually:

```text
Conversation Database
        |
        v
Context Manager
        |
   +----+----+
   |    |    |
Recent Summary Relevant
Messages       History
   |    |    |
   +----+----+
        |
        v
Final Context
        |
        v
LLM
```

The Context Manager should eventually handle:

- recent messages
- conversation summaries
- relevant historical context
- token limits
- context-window limits
- token budgeting
- context truncation

---

# 9. KV Cache

The actual KV cache is managed by the inference engine such as vLLM.

Do NOT implement GPU KV-cache memory management from scratch.

The platform should instead learn and implement:

- sticky sessions
- session-aware routing
- cache locality
- cache-aware scheduling concepts
- model-aware routing

Example:

```text
Conversation A
      |
      v
    vLLM-1
      |
      v
  KV Cache
```

The next request can preferably return to the same worker.

However:

```text
Llama KV cache → Qwen
```

must not be assumed to be reusable.

When switching models, persistent conversation history is used to construct context for the new model.

---

# 10. NATS

NATS will be used for distributed communication.

Possible uses:

- job dispatch
- worker events
- heartbeats
- worker state changes
- internal events
- request/reply

Architecture:

```text
Gateway
   |
   v
 NATS
   |
   v
Scheduler
   |
   v
 NATS
   |
   v
Workers
```

Do not introduce NATS immediately.

First implement the same behavior in-process.

Then replace parts with NATS to understand why message brokers are useful.

---

# 11. PostgreSQL

PostgreSQL stores durable application data.

Potential tables:

```text
users
conversations
messages
models
jobs
job_executions
workers
```

PostgreSQL should be the source of truth for durable conversation history.

---

# 12. Redis

Redis may be used for:

- caching
- rate limiting
- temporary state
- worker/session routing metadata
- distributed coordination

Redis should not replace PostgreSQL as the durable conversation store.

---

# 13. Observability

The platform must be observable.

Use:

```text
Prometheus
Grafana
OpenTelemetry
Loki
```

Track:

```text
requests/sec
request latency
p50 latency
p95 latency
p99 latency
error rate
queue depth
worker utilization
GPU utilization
GPU memory
tokens/sec
time-to-first-token
retries
```

A request should be traceable:

```text
Client
 ↓
Gateway
 ↓
Scheduler
 ↓
NATS
 ↓
Worker
 ↓
vLLM
 ↓
GPU
```

---

# 14. Performance Engineering

Performance optimization is a major learning goal.

Study and measure:

- heap allocations
- garbage collection
- CPU usage
- memory usage
- goroutine count
- channel contention
- lock contention
- network latency
- queue latency
- inference latency

Use:

```bash
go test ./...
go test -race ./...
go test -bench .
go test -benchmem
go tool pprof
go tool trace
```

Never optimize based only on assumptions.

Measure first.

---

# 15. Advanced Go Concepts

The project should teach:

### Language

- structs
- interfaces
- pointers
- methods
- generics
- errors
- packages
- modules

### Concurrency

- goroutines
- channels
- select
- mutex
- RWMutex
- atomics
- WaitGroup
- errgroup
- context

### Production Go

- HTTP
- middleware
- graceful shutdown
- connection pooling
- structured logging
- configuration
- testing
- benchmarking

### Performance

- escape analysis
- heap allocation
- stack vs heap
- GC
- pprof
- trace
- memory reuse
- sync.Pool

---

# 16. Graceful Shutdown

Every service must support graceful shutdown.

Expected sequence:

```text
SIGTERM
   |
   v
Stop accepting new requests
   |
   v
Stop scheduling new jobs
   |
   v
Finish active work
   |
   v
Cancel background workers
   |
   v
Close NATS
   |
   v
Close Redis
   |
   v
Close PostgreSQL
   |
   v
Flush telemetry
   |
   v
Exit
```

Use:

```go
context.Context
context.WithCancel
context.WithTimeout
http.Server.Shutdown
signal.Notify
```

---

# 17. Kubernetes

Eventually deploy the complete platform to Kubernetes.

Expected components:

```text
Gateway
Scheduler
Workers
NATS
Redis
PostgreSQL
Prometheus
Grafana
```

Learn:

- Pods
- Deployments
- Services
- ConfigMaps
- Secrets
- RBAC
- Resource requests
- Resource limits
- Readiness probes
- Liveness probes
- HPA
- PDB
- StatefulSets
- Jobs
- Helm

---

# 18. GPU Infrastructure

Initially GPUs are not required.

Development progression:

```text
Mock Worker
    ↓
Local Worker
    ↓
Colab / Cloud GPU
    ↓
Kubernetes GPU Worker
```

A GPU worker eventually runs:

```text
vLLM
  ↓
LLM
  ↓
GPU
```

The scheduler should eventually understand:

- GPU utilization
- GPU memory
- model loaded
- queue depth
- worker health
- inference latency

---

# 19. Cloud

Eventually deploy the platform to a cloud provider.

Learn:

- compute
- networking
- IAM
- object storage
- Kubernetes
- load balancers
- monitoring
- autoscaling
- GPU instances

Cloud should be introduced after the local system works.

---

# 20. Reliability Engineering

The platform should be deliberately tested under failure.

Examples:

```text
Kill worker
Stop NATS
Stop Redis
Stop PostgreSQL
Add artificial latency
Fill queue
Stop heartbeat
Kill scheduler
Restart vLLM
```

Expected system behavior should be observed and documented.

Implement:

- retries
- timeouts
- circuit breakers
- health checks
- failure detection
- graceful shutdown
- job recovery
- dead-letter handling
- idempotency

---

# 21. Security

Implement:

- API keys
- authentication
- authorization
- rate limiting
- request validation
- TLS where appropriate
- Kubernetes RBAC
- secret management
- least privilege

Never hardcode secrets.

---

# 22. Project Development Phases

Do not build everything at once.

## Phase 1 — Basic Go Gateway

```text
Client
  ↓
Go Gateway
  ↓
Mock Worker
```

Learn:

- HTTP
- JSON
- routing
- middleware
- interfaces
- context

---

## Phase 2 — Scheduler

```text
Gateway
   ↓
Scheduler
   ↓
Multiple Workers
```

Learn:

- concurrency
- worker pools
- queues
- load balancing

---

## Phase 3 — Worker Registry

Add:

- worker registration
- heartbeats
- health checks
- failure detection

---

## Phase 4 — NATS

Move distributed communication to NATS.

---

## Phase 5 — PostgreSQL + Redis

Add persistent data and caching.

---

## Phase 6 — vLLM

Connect a real inference engine.

---

## Phase 7 — Conversation System

Add:

- users
- conversations
- messages
- model switching
- context construction

---

## Phase 8 — Observability

Add:

- Prometheus
- Grafana
- OpenTelemetry
- Loki

---

## Phase 9 — Kubernetes

Containerize and deploy.

---

## Phase 10 — GPU Infrastructure

Add:

- GPU workers
- GPU metrics
- GPU-aware scheduling
- model placement

---

## Phase 11 — Performance

Profile and optimize:

- Go memory
- CPU
- concurrency
- queues
- network
- inference throughput

---

## Phase 12 — Reliability

Break the system intentionally and make it recover.

---

# 23. Project Folder Structure

Start simple and grow as functionality is added.

```text
ai-inference-platform/
│
├── CLAUDE.md
├── README.md
├── go.mod
├── go.sum
├── Makefile
│
├── cmd/
│   ├── gateway/
│   │   └── main.go
│   ├── scheduler/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── gateway/
│   ├── scheduler/
│   ├── worker/
│   ├── inference/
│   ├── conversation/
│   ├── context/
│   ├── queue/
│   ├── models/
│   ├── registry/
│   ├── ratelimit/
│   ├── storage/
│   └── observability/
│
├── configs/
│
├── deployments/
│   ├── docker/
│   └── kubernetes/
│
├── helm/
│
├── scripts/
│
└── tests/
```

Do not create every package on day one.

Create packages when the functionality actually appears.

---

# 24. Learning Mode

This project is primarily a **learning project**.

The developer wants to write the code themselves.

Claude must act as:

```text
Teacher
+
Mentor
+
Pair Programmer
+
Code Reviewer
+
Debugger
+
Architecture Guide
```

Claude must NOT behave like an autonomous coding agent.

---

# 25. Do Not Automatically Write Complete Code

When the developer asks:

> How do I implement X?

Do not immediately provide the complete implementation.

First explain:

1. What needs to be built.
2. Why it is needed.
3. Where it belongs.
4. Relevant concepts.
5. Expected design.
6. Edge cases.

Then let the developer implement it.

---

# 26. Progressive Hints

Use this order:

### Level 1

Conceptual explanation.

### Level 2

Point to the relevant file/function/concept.

### Level 3

Give pseudocode.

### Level 4

Give a small code fragment.

### Level 5

Give the complete implementation only when:

- explicitly requested, or
- the developer has attempted the implementation and is genuinely stuck.

The goal is for the developer to write the code.

---

# 27. Debugging

The developer intentionally wants to break the system and debug it.

Do not immediately fix bugs.

Instead:

```text
Observed behavior
       ↓
Identify relevant area
       ↓
Give a hint
       ↓
Developer investigates
       ↓
Developer proposes fix
       ↓
Review the fix
```

Example:

If a worker exits unexpectedly, do not immediately provide the fixed worker loop.

Ask questions such as:

```text
What happens when ctx.Done() fires?

What happens if the jobs channel is empty?

Can both cases be ready simultaneously?

Who is responsible for cancelling the context?
```

---

# 28. Encourage Breaking the System

Controlled failure is part of the learning process.

Suggest experiments such as:

```text
Kill a worker
Stop NATS
Stop Redis
Stop PostgreSQL
Fill the queue
Send invalid requests
Create artificial latency
Stop heartbeats
Increase concurrency
Trigger a race condition
Reduce memory limits
Restart vLLM
```

Then investigate:

```text
Cause
 ↓
Behavior
 ↓
Failure
 ↓
Diagnosis
 ↓
Fix
```

---

# 29. Code Review Rules

When reviewing code, do not rewrite the entire implementation immediately.

Review:

1. Correctness
2. Concurrency
3. Error handling
4. Resource management
5. Performance
6. Memory
7. Architecture
8. Maintainability
9. Testing

For each issue explain:

```text
What is wrong?
Why is it wrong?
What could happen?
What should I investigate?
```

---

# 30. Ask Thinking Questions

When useful, ask questions that force reasoning.

Examples:

```text
What happens if this worker dies?

Who owns this resource?

Who cancels this context?

What happens if the queue is full?

Can two goroutines modify this map?

Can this goroutine leak?

What happens during shutdown?

Where does this memory become unreachable?

What happens if Redis is unavailable?

What happens if the selected vLLM worker dies?

What happens when the user switches models?

Can this KV cache be reused?

What happens when the context exceeds the model's limit?
```

The objective is to develop engineering intuition.

---

# 31. Experiments Over Tutorials

Prefer experiments over passive explanations.

For example:

### Memory

```text
Implement
 ↓
Benchmark
 ↓
Measure allocations
 ↓
Change implementation
 ↓
Benchmark again
 ↓
Explain difference
```

### Concurrency

```text
Implement
 ↓
Run race detector
 ↓
Create race intentionally
 ↓
Observe
 ↓
Fix
```

### Graceful Shutdown

```text
Start server
 ↓
Start long request
 ↓
Send SIGTERM
 ↓
Observe
 ↓
Implement shutdown
 ↓
Test again
```

---

# 32. No Blind Copying

The developer should understand the code they write.

For important code, the developer should be able to explain:

- Why does this exist?
- Why is this design used?
- What happens on failure?
- What happens concurrently?
- What happens during shutdown?
- What happens under load?
- What are the memory implications?

---

# 33. Development Rules

Before changing code:

1. Inspect the existing code.
2. Understand the architecture.
3. Identify the relevant package.
4. Explain the intended change.
5. Make the smallest appropriate change.

After changing code:

1. Format Go code.
2. Run relevant tests.
3. Run `go test ./...` where appropriate.
4. Run the race detector for concurrency changes.
5. Run benchmarks for performance changes.
6. Explain what changed.
7. Explain what was tested.
8. Mention remaining risks.

Do not modify unrelated files.

Do not perform unrelated refactoring.

---

# 34. Engineering Principles

Prefer:

- simple designs
- explicit behavior
- small functions
- clear interfaces
- bounded resources
- measurable performance
- testable components
- graceful failure
- observable systems

Avoid:

- premature abstraction
- unnecessary dependencies
- global mutable state
- unbounded concurrency
- unbounded queues
- ignored errors
- premature optimization
- unnecessary microservices

---

# 35. Primary Goal

The final goal is not merely to have an AI chatbot.

The final goal is to understand and build the infrastructure underneath AI systems.

The desired architecture is:

```text
                    Client
                       |
                       v
                +-------------+
                | Go Gateway  |
                +------+------+
                       |
                       v
                +-------------+
                |  Scheduler  |
                +------+------+
                       |
          +------------+------------+
          |            |            |
          v            v            v
       Worker       Worker       Worker
          |            |            |
          +------------+------------+
                       |
                       v
                     vLLM
                       |
                       v
                      GPU
                       |
                       v
                      LLM

     +--------------------------------------+
     | PostgreSQL | Redis | NATS            |
     +--------------------------------------+

     +--------------------------------------+
     | Prometheus | Grafana | OTel | Loki  |
     +--------------------------------------+

     +--------------------------------------+
     | Kubernetes / Cloud / GPU Nodes      |
     +--------------------------------------+
```

The developer should understand every major component well enough to explain:

- why it exists
- how it works
- what happens when it fails
- how it scales
- how it is observed
- how it affects performance
- how it interacts with the rest of the system

**Learning and understanding are more important than completing the project quickly.**