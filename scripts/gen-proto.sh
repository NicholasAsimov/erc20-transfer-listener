#!/bin/bash

# Generate Go code from protobuf definitions

PROTO_DIR="api/proto"
OUTPUT_DIR="."

# Generate Go gRPC code
protoc -I "$PROTO_DIR" \
  --go_out="$OUTPUT_DIR" \
  --go-grpc_out="$OUTPUT_DIR" \
  "$PROTO_DIR/transfers/v1/transfers.proto"

echo "Proto code generation complete"
