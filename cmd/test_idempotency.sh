#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <event_id>"
  echo "Example: $0 evt_1ABC123..."
  exit 1
fi

EVENT_ID="$1"

echo "Resending event $EVENT_ID 5 times to test idempotency..."
for i in {1..5}; do
  echo "  Attempt $i"
  stripe events resend "$EVENT_ID"
done
echo "Done. Check webhook_events table — should have exactly 1 row for event $EVENT_ID."
