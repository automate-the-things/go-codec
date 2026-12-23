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
# trivy is a release download, not a Go module: its version is .trivy-version
# (the one declaration, shared with scripts/install-trivy.sh and nightly.yml),
# and these are the SHA-256 sums of that release's Linux tarballs. Bumping
# .trivy-version without them fails the image build.
TRIVY_SHA256_LINUX_64BIT=c9504e6ff8184b91e8e7266c84ad8538f76347f1e5488e07cb083855883cd9a6
TRIVY_SHA256_LINUX_ARM64=fd74c0251b136a68532f1cdbe38c3a52c2da1b4f11b0b81f643babfbc36ca595
