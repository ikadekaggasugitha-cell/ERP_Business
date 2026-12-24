#!/usr/bin/env bash
set -euo pipefail

# Build all Compose services in small batches so Docker Desktop BuildKit does not
# run out of memory compiling 31 Go binaries at once.
BATCH_SIZE="${BATCH_SIZE:-4}"

SERVICES=(
  gl-service ap-service audit-service ar-service
  coa-service tax-service treasury-service user-service
  security-service masterdata-service org-service workflow-service
  procurement-service inventory-service manufacturing-service sales-service
  hr-service payroll-service reporting-service currency-service
  dimension-service fixedasset-service budget-service financialclose-service
  consolidation-service project-service asset-service maintenance-service
  crm-service localization-service document-service notification-service
  output-service
  job-scheduler-service
  migration-cockpit-service
  api-gateway
)

total=${#SERVICES[@]}
for ((i = 0; i < total; i += BATCH_SIZE)); do
  batch=("${SERVICES[@]:i:BATCH_SIZE}")
  echo "==> Building batch $((i / BATCH_SIZE + 1)): ${batch[*]}"
  docker compose build "${batch[@]}"
done

echo "==> Starting stack..."
docker compose up -d
