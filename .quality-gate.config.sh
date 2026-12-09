# quality-gate configuration for the fabmade quality gate (gate.sh).
#
# The conformance suite needs the envtest binaries (etcd, kube-apiserver),
# which only `make test` provisions. Plain `go test ./...` panics without them.
# setup-envtest is installed into GOPATH/bin, which is not always on PATH.

QG_LINT=""
QG_TEST='PATH="$PATH:$(go env GOPATH)/bin" TEST_ZONE_NAME=example.com. make test'
QG_BUILD="go build ./... && helm lint charts/cert-manager-webhook-ionos"
QG_DOCS=""
