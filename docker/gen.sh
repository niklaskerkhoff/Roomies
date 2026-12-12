#!/bin/sh
# Runs inside the `gen` container, see `make gen`.
set -eu
cd /app/backend
sqlc generate
oapi-codegen -config internal/http/api/oapi-codegen.yaml ../api/openapi.yaml
cd /app
openapi-typescript api/openapi.yaml --default-non-nullable=false -o packages/api/src/schema.gen.ts
