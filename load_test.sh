#!/bin/bash
# --- Configuration ---
TARGET_URL="http://localhost:9999/text"
DURATION="10s"
RATE="550"  # 0 = unlimited, or set specific rate like "1000/1s"
BODY_CONTENT='{"name": "string"}'
TEMP_BODY_FILE="temp_body.json"
OUTPUT_FILE="results.bin"

echo "Starting load test on ${TARGET_URL} for ${DURATION}..."

# Write body content
echo "${BODY_CONTENT}" > "${TEMP_BODY_FILE}"

# Execute attack with proper rate configuration
echo "POST ${TARGET_URL}" | vegeta attack \
    -duration=${DURATION} \
    -rate=${RATE} \
    -workers=100 \
    -max-workers=100 \
    -connections=100 \
    -body="${TEMP_BODY_FILE}" \
    -header="Accept: application/json, application/xml" \
    -header="Content-Type: application/json" \
    | tee "${OUTPUT_FILE}"

if [ -f "${OUTPUT_FILE}" ]; then
    echo -e "\n============================================="
    echo "✅ Load Test Complete. Generating Report..."
    echo "============================================="
    vegeta report "${OUTPUT_FILE}"
else
    echo -e "\n❌ ERROR: No results file generated."
fi

rm -f "${TEMP_BODY_FILE}"
