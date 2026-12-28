# syntax=docker/dockerfile:1
# Devcontainer image (devcontainer.md): base, toolchain and integration, with
# a build-only tools stage. Tool versions come from tool-pins.sh (trivy's
# from .trivy-version). No ARG or
# ENV carries a proxy: each fetch reads the goproxy or apt_proxy secret.

FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS base
ENV GOTOOLCHAIN=local \
    GOPATH=/go \
    GOMODCACHE=/opt/go/mod \
    CGO_ENABLED=1
RUN groupadd --gid 10001 dev && \
    useradd --uid 10001 --gid 10001 --no-create-home --home-dir /tmp --shell /usr/sbin/nologin dev
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=secret,id=goproxy \
    set -eu; \
    GO_BUILD_PROXY="$(cat /run/secrets/goproxy 2>/dev/null || :)"; \
    GOPROXY="${GO_BUILD_PROXY:-https://proxy.golang.org}"; export GOPROXY; \
    go mod download; \
    chmod -R a+rX /opt/go/mod; \
    chown 10001:10001 /src
ENV GOPROXY=off

# Build-only: compiles the pinned tools; only /out leaves this stage.
FROM base AS tools
COPY build/docker/devcontainer/tool-pins.sh /tmp/tool-pins.sh
RUN --mount=type=secret,id=goproxy \
    set -eu; \
    . /tmp/tool-pins.sh; \
    GO_BUILD_PROXY="$(cat /run/secrets/goproxy 2>/dev/null || :)"; \
    GOPROXY="${GO_BUILD_PROXY:-https://proxy.golang.org}"; export GOPROXY; \
    export GOBIN=/out CGO_ENABLED=0; \
    go install -trimpath "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION}"; \
    go install -trimpath "golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION}"; \
    go install -trimpath "google.golang.org/protobuf/cmd/protoc-gen-go@${PROTOC_GEN_GO_VERSION}"; \
    go install -trimpath "github.com/rhysd/actionlint/cmd/actionlint@${ACTIONLINT_VERSION}"; \
    mkdir /tmp/gosec; cd /tmp/gosec; \
    go mod init gosecbuild; \
    go get "github.com/securego/gosec/v2/cmd/gosec@${GOSEC_VERSION}" "golang.org/x/tools@${XTOOLS_VERSION}"; \
    go install -trimpath -ldflags "-X main.Version=${GOSEC_VERSION}" github.com/securego/gosec/v2/cmd/gosec

# trivy: the release tarball at .trivy-version, checked against the SHA-256
# in tool-pins.sh before it is unpacked.
COPY .trivy-version /tmp/.trivy-version
RUN set -eu; \
    . /tmp/tool-pins.sh; \
    v="$(awk '{for(i=1;i<=NF;i++){n++;t=$i}} END{if(n==1)print t}' /tmp/.trivy-version)"; \
    printf '%s' "$v" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; \
    case "$(uname -m)" in \
      x86_64) a=Linux-64bit; sum="$TRIVY_SHA256_LINUX_64BIT" ;; \
      aarch64|arm64) a=Linux-ARM64; sum="$TRIVY_SHA256_LINUX_ARM64" ;; \
      *) echo "no trivy pin for $(uname -m)" >&2; exit 1 ;; \
    esac; \
    curl -sSfL --proto '=https' --tlsv1.2 -o /tmp/trivy.tar.gz \
      "https://github.com/aquasecurity/trivy/releases/download/v${v}/trivy_${v}_${a}.tar.gz"; \
    printf '%s  %s\n' "$sum" /tmp/trivy.tar.gz | sha256sum -c -; \
    tar -xzf /tmp/trivy.tar.gz -C /tmp trivy; \
    install -m 0755 /tmp/trivy /out/trivy; \
    rm -f /tmp/trivy.tar.gz /tmp/trivy

FROM base AS toolchain
RUN --mount=type=secret,id=apt_proxy \
    set -eu; \
    p="$(cat /run/secrets/apt_proxy 2>/dev/null || :)"; \
    if [ -n "$p" ]; then printf 'Acquire::http::Proxy "%s";\n' "$p" > /etc/apt/apt.conf.d/90proxy; fi; \
    apt-get update; \
    apt-get install -y --no-install-recommends protobuf-compiler make git bash jq; \
    rm -rf /var/lib/apt/lists/* /etc/apt/apt.conf.d/90proxy
COPY --from=tools /out/ /usr/local/bin/
COPY build/docker/devcontainer/tool-pins.sh /usr/local/share/tool-pins.sh
ENV HOME=/tmp
USER 10001:10001

FROM base AS integration
COPY --chown=10001:10001 . /src
ENV HOME=/tmp \
    GOCACHE=/tmp/gocache \
    GO_CODEC_INTEGRATION_IMAGE=1
USER 10001:10001
CMD ["sh", "-c", "go test -race -count=1 -tags=\"${IT_GO_TAGS:-integration}\" ./..."]
