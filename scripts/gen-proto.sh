#!/usr/bin/env bash

set -e

PROTO_DIR=proto
GEN_DIR=gen

rm -rf ${GEN_DIR}
mkdir -p ${GEN_DIR}

for service in common user task habit calendar priority notification gateway; do
  protoc \
    --proto_path=. \
    --go_out=${GEN_DIR} \
    --go_opt=module=github.com/stevin29-kv/personal-life-orchestrator \
    --go-grpc_out=${GEN_DIR} \
    --go-grpc_opt=module=github.com/stevin29-kv/personal-life-orchestrator \
    ${PROTO_DIR}/${service}/*.proto
done

# Move files from gen/gen/* to gen/* if needed
if [ -d "${GEN_DIR}/gen" ]; then
  mv ${GEN_DIR}/gen/* ${GEN_DIR}/ 2>/dev/null || true
  rmdir ${GEN_DIR}/gen 2>/dev/null || true
fi
