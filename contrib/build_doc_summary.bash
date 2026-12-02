#!/bin/bash
echo Packages:
go list -json ./... | jq -c '{"pkg": .Dir | sub("'"${PWD}"'"; "."), "desc": .Doc}'
echo "Use \`go doc ./pkg/foo\` format to navigate quickly."
