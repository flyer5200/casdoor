#!/bin/bash
set -e

#try to connect to google to determine whether user need to use proxy
if curl www.google.com -o /dev/null --connect-timeout 5 2> /dev/null; then
    echo "Successfully connected to Google, no need to use Go proxy"
else
    echo "Google is blocked, Go proxy is enabled: GOPROXY=https://goproxy.cn,direct"
    export GOPROXY="https://goproxy.cn,direct"
fi

target_os="${TARGETOS:-linux}"
target_arch="${TARGETARCH:-$(go env GOARCH)}"

CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arch" \
    go build -ldflags="-w -s" -o "server_${target_os}_${target_arch}" .
