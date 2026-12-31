#!/usr/bin/env bash
# Deploys sl-api to the local k3d cluster: builds the image, runs the
# migrations, then replaces the API.
#
#   ./scripts/deploy-local.sh           deploys the latest main on GitHub
#   ./scripts/deploy-local.sh <commit>  deploys any commit or branch, also to go back
#
# Only committed code is deployed, together with the manifests of that commit.
set -euo pipefail
cd "$(dirname "$0")/.."

# Fixed on purpose, so this can never reach another cluster.
CONTEXT=k3d-personal
NAMESPACE=sl-api
REGISTRY=localhost:5000

step() {
  echo
  echo "==> $1"
}

fail() {
  echo "FAIL: $1" >&2
  exit 1
}

k() {
  kubectl --context "$CONTEXT" "$@"
}

if [ $# -gt 0 ]; then
  ref=$1
else
  git fetch --quiet origin main
  ref=origin/main
fi
tag=$(git rev-parse --verify --quiet --short=7 "$ref^{commit}") || fail "unknown commit: $ref"

k get --raw /readyz >/dev/null 2>&1 ||
  fail "the cluster is not running. Start it with: k3d cluster start personal"

manifests=$(mktemp -d)
trap 'rm -rf "$manifests"' EXIT
git archive "$tag" k8s | tar -x -C "$manifests"
grep -rq __TAG__ "$manifests/k8s" ||
  fail "$tag is older than this script, so its manifests cannot be deployed with it"
grep -rl __TAG__ "$manifests/k8s" | xargs sed -i "s/__TAG__/$tag/g"

step "image $tag"
if curl -sf -o /dev/null "http://$REGISTRY/v2/sl-api/manifests/$tag" \
  -H 'Accept: application/vnd.oci.image.index.v1+json' \
  -H 'Accept: application/vnd.oci.image.manifest.v1+json' \
  -H 'Accept: application/vnd.docker.distribution.manifest.v2+json'; then
  echo "already in the registry"
else
  git archive --format=tar "$tag" | docker build -t "$REGISTRY/sl-api:$tag" -
  docker push "$REGISTRY/sl-api:$tag"
fi

step "database"
k apply --server-side -f "$manifests/k8s/namespace.yaml" -f "$manifests/k8s/config.yaml"
k apply --server-side -R -f "$manifests/k8s/postgres/"
k -n "$NAMESPACE" rollout status statefulset/postgres --timeout=120s

# The API is only replaced once the migrations worked. A Job cannot be run
# twice, so one left from an earlier deploy of this commit is removed first.
step "migrations"
job=job/migrate-$tag
k -n "$NAMESPACE" delete "$job" --ignore-not-found
k apply --server-side -R -f "$manifests/k8s/migrate/"
state=""
for _ in $(seq 1 90); do
  state=$(k -n "$NAMESPACE" get "$job" \
    -o jsonpath='{.status.conditions[?(@.status=="True")].type}')
  case "$state" in *Complete* | *Failed*) break ;; esac
  sleep 2
done
k -n "$NAMESPACE" logs "$job" --tail=5 || true
case "$state" in
  *Complete*) ;;
  *) fail "migrations did not finish, so the API was left as it was" ;;
esac

step "API"
k apply --server-side -R -f "$manifests/k8s/api/"
k -n "$NAMESPACE" rollout status deployment/sl-api --timeout=120s

echo
echo "$tag is running at http://sl-api.localhost:8080"
