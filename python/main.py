"""
Multi-agent across machines - Python initiator.

Submit a multi-step analysis intent. The analyzer agent processes it on
one machine, then the summarizer agent picks it up on another machine.
AXME handles durable delivery and recovery across machine boundaries.

Usage:
    pip install axme
    export AXME_API_KEY="your-key"
    python main.py
"""

import os
from axme import AxmeClient, AxmeClientConfig


def main():
    client = AxmeClient(
        AxmeClientConfig(api_key=os.environ["AXME_API_KEY"])
    )

    # Submit a multi-step analysis across two agents on different machines
    intent_id = client.send_intent(
        {
            "intent_type": "intent.analysis.multi_step.v1",
            "to_agent": "agent://myorg/production/analyzer",
            "payload": {
                "job_id": "JOB-2026-0088",
                "dataset": "server-logs-march",
                "analysis_type": "anomaly_detection",
                "time_range": "2026-03-01/2026-03-26",
            },
        }
    )
    print(f"Intent submitted: {intent_id}")

    # Watch the lifecycle across both agents
    print("Watching lifecycle...")
    for event in client.observe(intent_id):
        status = event.get("status", "")
        print(f"  [{status}] {event.get('event_type', '')}")
        if status in ("COMPLETED", "FAILED", "TIMED_OUT", "CANCELLED"):
            break

    intent = client.get_intent(intent_id)
    print(f"\nFinal status: {intent['intent']['lifecycle_status']}")


if __name__ == "__main__":
    main()
