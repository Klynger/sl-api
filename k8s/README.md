# Kubernetes manifests

What sl-api needs to run in a Kubernetes cluster. It lives here, next to the code, so everything about the app goes away with the app. The cluster itself (k3d config, image registry) lives in [personal-infra](https://github.com/Klynger/personal-infra), which only knows that sl-api exists.

For now these are applied to the local k3d cluster from personal-infra by [`scripts/deploy-local.sh`](../scripts/deploy-local.sh), always with server-side apply (`--server-side`). The API server then tracks which fields kubectl owns and compares only those, so fields it fills in itself, like the defaults inside the Postgres volume claim template, no longer show up as changes on every apply. Server-side apply prints `serverside-applied` whether or not anything changed, so use `kubectl diff --server-side -f <file>` to see what an apply would actually change.

## Config and secrets

Plain settings live in the `sl-api` ConfigMap (`k8s/config.yaml`), committed like any other manifest. Each secret value is its own Secret, named `production--sl-api--<name>` with the value under the key `value`, following the same naming as a cloud secret manager so the move to one later is one-to-one. Manifests read them one at a time:

```yaml
valueFrom:
  secretKeyRef:
    name: production--sl-api--db-password
    key: value
```

Secret values are not committed. They live in `k8s/secrets.env`, ignored by Git, one `<secret-name>=<value>` per line. Create it from the example and set real values, then load every line as its own Secret:

```bash
cp k8s/secrets.env.example k8s/secrets.env   # then edit the values
kubectl apply --server-side -f k8s/namespace.yaml
grep -v '^#' k8s/secrets.env | while IFS='=' read -r name value; do
  [ -n "$name" ] && kubectl -n sl-api create secret generic "$name" --from-literal=value="$value" \
    --dry-run=client -o yaml | kubectl apply --server-side -f -
done
```

Running the loop again updates the Secrets in place.

## Postgres

The app has its own Postgres in the `sl-api` namespace. The API and migrations connect with the same user Postgres creates on first start. Postgres reads its user, password and database name only when it first creates its data folder, so changing those values later changes the Secrets but not the database.

```bash
kubectl apply --server-side -f k8s/config.yaml -R -f k8s/postgres/
kubectl -n sl-api rollout status statefulset/postgres
```

Inside the namespace the database is reachable as `postgres:5432`. Its data lives on the `data-postgres-0` volume claim, which is kept when the StatefulSet is deleted. Deleting the data is always a deliberate step: delete that claim, or the whole `sl-api` namespace, which takes everything in it.

Open a SQL shell:

```bash
kubectl -n sl-api exec -it postgres-0 -- psql -U shoppinglist_user -d shoppinglist_db
```

## API and migrations

The API runs as the `sl-api` Deployment, reachable inside the cluster as the `sl-api` Service on port 80. From this machine it is reachable at `http://sl-api.localhost:8080`: port 8080 goes to Traefik (the k3d port mapping in personal-infra), and the `sl-api` Ingress routes that hostname to the Service. Any `*.localhost` name resolves to this machine, so each app in the cluster can have its own. Migrations run as a Job named `migrate-<tag>`, separate from the API. The old version keeps serving while they run, so every migration must keep working with it (expand/contract).

### Deploying

With the cluster running:

```bash
./scripts/deploy-local.sh            # the latest main on GitHub
./scripts/deploy-local.sh <commit>   # any commit or branch
```

It builds the image from that commit, never from uncommitted changes, pushes it to the local registry, runs the migrations and replaces the API once they succeed. If they fail, the running version stays.

The tag is not committed. The manifests say `__TAG__` and the script fills in the commit, so a deploy needs no change in Git. Apply `k8s/api` and `k8s/migrate` only through the script. To see which version is running:

```bash
kubectl -n sl-api get deployment sl-api -o jsonpath='{.spec.template.spec.containers[0].image}{"\n"}'
```

Old Jobs stay until deleted (`kubectl -n sl-api delete job migrate-<old-tag>`).

### Rolling back

Deploy the previous commit with the same script. The API goes back to the old code and the schema stays as it is, which is safe because migrations only add what older code ignores. Undoing a migration is a separate, deliberate step, and needs the newer image, since only it contains that migration's `down`.

## Using it day to day

Starting and stopping the cluster is covered in [personal-infra](https://github.com/Klynger/personal-infra#running-it-day-to-day). With the cluster running:

```bash
kubectl -n sl-api get pods                     # postgres-0 and sl-api-... Running
curl -i http://sl-api.localhost:8080/livez     # 200
```

To use the app, run the frontend against the cluster's API, from the [shopping-list-app](https://github.com/Klynger/shopping-list-app) checkout:

```bash
API_URL=http://sl-api.localhost:8080 pnpm dev   # then open http://localhost:5173
```

The database starts empty: there is no seed in the cluster yet, so register a user through the frontend.

This repo's `docker compose up` can run at the same time: it serves the API on `localhost:8090`, while the cluster holds 8080. Point the frontend at either one with its `API_URL`.

### What deletes the data

| Action | Postgres data |
|---|---|
| Stopping, starting or rebooting the cluster | Kept |
| `kubectl -n sl-api delete statefulset postgres` | Kept: the volume claim stays |
| `kubectl -n sl-api delete pvc data-postgres-0` | **Deleted**: the storage is removed along with its claim |
| `kubectl delete namespace sl-api` | **Deleted**, with everything else in the namespace |
| `k3d cluster delete personal` | **Deleted**, with the whole cluster |
