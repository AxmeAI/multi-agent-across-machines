# Multi-Agent Across Machines

LangGraph coordinates agents in one process. AXME coordinates them across machines - with durable state and automatic recovery.

LangGraph and CrewAI are great for multi-agent workflows, but they run in a single process on a single machine. What happens when your analyzer agent runs on a GPU server in us-east-1 and your summarizer agent runs on a CPU instance in eu-west-1? You end up building message queues, retry logic, state persistence, and failure recovery from scratch. AXME handles all of that.

> **Alpha** - Built with [AXME](https://github.com/AxmeAI/axme) (AXP Intent Protocol).
> [cloud.axme.ai](https://cloud.axme.ai) - [contact@axme.ai](mailto:contact@axme.ai)

---

## The Problem

You need two agents to collaborate, but they run on different machines. Your options:

### LangGraph / CrewAI (single process only)

```python
# Everything must run in one process
graph = StateGraph(AgentState)
graph.add_node("analyzer", analyzer_agent)
graph.add_node("summarizer", summarizer_agent)
graph.add_edge("analyzer", "summarizer")
app = graph.compile()

# What if analyzer is on Machine A and summarizer is on Machine B?
# You need: message queue + serialization + retry logic + state store
# + health checks + dead letter queue + monitoring + ...
```

### AXME (cross-machine, durable, 4 lines)

```python
intent_id = client.send_intent({
    "intent_type": "intent.analysis.multi_step.v1",
    "to_agent": "agent://myorg/production/analyzer",
    "payload": {"job_id": "JOB-2026-0088", "dataset": "server-logs-march"},
})
result = client.wait_for(intent_id)
```

---

## Quick Start

### Python

```bash
pip install axme
export AXME_API_KEY="your-key"   # Get one: axme login
```

```python
from axme import AxmeClient, AxmeClientConfig
import os

client = AxmeClient(AxmeClientConfig(api_key=os.environ["AXME_API_KEY"]))

intent_id = client.send_intent({
    "intent_type": "intent.analysis.multi_step.v1",
    "to_agent": "agent://myorg/production/analyzer",
    "payload": {
        "job_id": "JOB-2026-0088",
        "dataset": "server-logs-march",
        "analysis_type": "anomaly_detection",
        "time_range": "2026-03-01/2026-03-26",
    },
})

print(f"Submitted: {intent_id}")
result = client.wait_for(intent_id)
print(f"Done: {result['status']}")
```

### Go

```bash
go get github.com/AxmeAI/axme-sdk-go
```

```go
client, _ := axme.NewClient(axme.ClientConfig{APIKey: os.Getenv("AXME_API_KEY")})

intentID, _ := client.SendIntent(ctx, map[string]any{
    "intent_type":  "intent.analysis.multi_step.v1",
    "to_agent":     "agent://myorg/production/analyzer",
    "job_id":        "JOB-2026-0088",
    "dataset":       "server-logs-march",
    "analysis_type": "anomaly_detection",
    "time_range":    "2026-03-01/2026-03-26",
}, axme.RequestOptions{})

fmt.Printf("Submitted: %s\n", intentID)
result, _ := client.WaitFor(ctx, intentID, axme.ObserveOptions{})
fmt.Printf("Done: %v\n", result["status"])
```

---

## Before / After

| | LangGraph / CrewAI | AXME |
|---|---|---|
| Multi-agent | Single process only | Across machines, regions, clouds |
| Agent crashes mid-task | Lost state, restart from scratch | Automatic recovery, durable delivery |
| Network failure | You build retry logic | Built-in retry with backoff (3 attempts) |
| State persistence | You build it (Redis, DB, etc.) | Built-in (every intent is durable) |
| Mixed languages | Python only | Python, Go, TypeScript, Java, .NET |
| Agent on GPU server + agent on CPU | Build your own message queue | Just connect both agents |
| Observability | Custom logging | Built-in lifecycle tracking |
| Setup time | Days (queues + state + retries) | Minutes (SDK + API key) |

---

## How It Works

```
  Machine A                    AXME Cloud                    Machine B
+-----------+  send_intent()   +----------------+  deliver   +-----------+
|           | ---------------> |                | ---------> |           |
| Initiator |                  |                |            | Analyzer  |
|           |                  |   Durable      |  result    |  (agent)  |
|           |                  |   State +      | <--------- |           |
|           |                  |   Routing      |            +-----------+
|           |                  |                |
|           |                  |   Automatic    |  deliver   +-----------+
|           |                  |   Recovery     | ---------> |           |
|           | <- COMPLETED --- |                |            | Summarizer|
|           |                  |   3 retry      |  result    |  (agent)  |
+-----------+                  |   attempts     | <--------- |           |
                               +----------------+            +-----------+
```

1. Initiator submits an **analysis intent** with job details
2. AXME delivers to the **analyzer agent** (Machine A, GPU server, any region)
3. Analyzer **scans server logs**, detects 12 anomalies, resumes with results
4. AXME durably delivers to the **summarizer agent** (Machine B, different server)
5. Summarizer **produces report**, workflow completes
6. If any agent crashes, AXME **retries automatically** (up to 3 attempts)

---

## More Languages

| Language | Directory | Install |
|----------|-----------|---------|
| [Python](python/) | `python/` | `pip install axme` |
| [Go](go/) | `go/` | `go get github.com/AxmeAI/axme-sdk-go` |

---

## Run the Full Example

### Prerequisites

```bash
# Install CLI (one-time)
curl -fsSL https://raw.githubusercontent.com/AxmeAI/axme-cli/main/install.sh | sh
# Open a new terminal, or run the "source" command shown by the installer

# Log in
axme login

# Install Python SDK
pip install axme
```

### Terminal 1 - submit the scenario

```bash
axme scenarios apply scenario.json
# Note the intent_id in the output
```

### Terminal 2 - start the analyzer agent

Get the agent key after scenario apply:

```bash
# macOS
cat ~/Library/Application\ Support/axme/scenario-agents.json | grep -A2 analyzer-agent-demo

# Linux
cat ~/.config/axme/scenario-agents.json | grep -A2 analyzer-agent-demo
```

Run in your language of choice:

```bash
# Python
AXME_API_KEY=<agent-key> python agent.py

# Go
cd go && AXME_API_KEY=<agent-key> go run ./cmd/agent/
```

### Verify

```bash
axme intents get <intent_id>
# lifecycle_status: COMPLETED
```

---

## Related

- [AXME](https://github.com/AxmeAI/axme) - project overview
- [AXP Spec](https://github.com/AxmeAI/axp-spec) - open Intent Protocol specification
- [AXME Examples](https://github.com/AxmeAI/axme-examples) - 20+ runnable examples across 5 languages
- [AXME CLI](https://github.com/AxmeAI/axme-cli) - manage intents, agents, scenarios from the terminal
- [Durable Execution with Human Approval](https://github.com/AxmeAI/durable-execution-with-human-approval) - human approval gates

---

Built with [AXME](https://github.com/AxmeAI/axme) (AXP Intent Protocol).
