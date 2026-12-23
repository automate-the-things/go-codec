# Tool pins for the devcontainer image (devcontainer.md §2), read by the
# Dockerfile's tools stage and by the Makefile. Every tool is a Go module
# fetched through the module proxy, so go.sum and the checksum database
# verify each download.
GO_VERSION=1.27.5
GOLANGCI_LINT_VERSION=v2.14.0
GOSEC_VERSION=v2.30.0
# gosec's own x/tools cannot read Go 1.27 export data; v0.53.0 can.
XTOOLS_VERSION=v0.53.0
GOVULNCHECK_VERSION=v1.10.0
PROTOC_GEN_GO_VERSION=v1.36.11
ACTIONLINT_VERSION=v1.7.12
