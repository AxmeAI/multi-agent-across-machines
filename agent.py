"""
Analyzer agent - scans server logs and detects anomalies.

Listens for intents via SSE. Simulates anomaly detection on a server log
dataset and resumes with results. The workflow then forwards to the
summarizer agent on a different machine.

Usage:
    export AXME_API_KEY="<agent-key>"
    python agent.py
"""

import os
import sys
import time

sys.stdout.reconfigure(line_buffering=True)

from axme import AxmeClient, AxmeClientConfig


AGENT_ADDRESS = "analyzer-agent-demo"


def handle_intent(client, intent_id):
    """Scan server logs for anomalies and resume with results."""
    intent_data = client.get_intent(intent_id)
    intent = intent_data.get("intent", intent_data)
    payload = intent.get("payload", {})
    if "parent_payload" in payload:
        payload = payload["parent_payload"]

    job_id = payload.get("job_id", "unknown")
    dataset = payload.get("dataset", "unknown")
    analysis_type = payload.get("analysis_type", "unknown")
    time_range = payload.get("time_range", "unknown")

    print(f"  Job: {job_id}")
    print(f"  Dataset: {dataset}")
    print(f"  Analysis: {analysis_type}")
    print(f"  Time range: {time_range}")

    print(f"  Scanning server logs...")
    time.sleep(1)

    print(f"  Detecting anomalies...")
    time.sleep(1)

    print(f"  Found 12 anomalies")
    time.sleep(1)

    result = {
        "action": "complete",
        "job_id": job_id,
        "anomalies_found": 12,
        "severity_distribution": {
            "critical": 2,
            "warning": 5,
            "info": 5,
        },
        "analyzed_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }

    client.resume_intent(intent_id, result)
    print(f"  Analysis complete. 12 anomalies (2 critical, 5 warning, 5 info)")
    print(f"  Workflow forwards to summarizer agent on another machine.")


def main():
    api_key = os.environ.get("AXME_API_KEY", "")
    if not api_key:
        print("Error: AXME_API_KEY not set.")
        print("Run the scenario first: axme scenarios apply scenario.json")
        print("Then get the agent key from ~/.config/axme/scenario-agents.json")
        sys.exit(1)

    client = AxmeClient(AxmeClientConfig(api_key=api_key))

    print(f"Agent listening on {AGENT_ADDRESS}...")
    print("Waiting for intents (Ctrl+C to stop)\n")

    for delivery in client.listen(AGENT_ADDRESS):
        intent_id = delivery.get("intent_id", "")
        status = delivery.get("status", "")

        if not intent_id:
            continue

        if status in ("DELIVERED", "CREATED", "IN_PROGRESS"):
            print(f"[{status}] Intent received: {intent_id}")
            try:
                handle_intent(client, intent_id)
            except Exception as e:
                print(f"  Error processing intent: {e}")


if __name__ == "__main__":
    main()
