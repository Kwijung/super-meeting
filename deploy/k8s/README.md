# Kubernetes Deployment Guide

## Prerequisites

- Kubernetes 1.28+
- Helm 3.12+
- `kubectl` configured for your cluster

## 1. Install Redis (Bitnami)

LiveKit requires a Redis instance for pub/sub coordination between replicas.

```bash
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update
helm install redis bitnami/redis \
  --set auth.enabled=false \
  --set architecture=standalone
```

Wait for Redis to become ready:

```bash
kubectl rollout status statefulset/redis-master
```

## 2. Install LiveKit Server (Helm)

```bash
helm repo add livekit https://helm.livekit.io
helm repo update
helm install livekit livekit/livekit-server -f deploy/k8s/livekit-values.yaml
```

> **Production note:** Replace the `devkey`/`devsecret-at-least-32-chars-long-xxxxx` values with a
> Kubernetes Secret or SealedSecret. Do not commit real secrets to this file.
>
> ```bash
> kubectl create secret generic livekit-keys \
>   --from-literal=keys="<your-api-key>: <your-api-secret>"
> ```
> Then reference it in `livekit-values.yaml` via `existingSecret`.

## 3. Deploy In-Cluster PostgreSQL (Dev/Demo)

The `postgres.yaml` manifest provides a single-replica PostgreSQL 16 StatefulSet for
development and demo use. It is **not recommended for production**.

```bash
kubectl apply -f deploy/k8s/postgres.yaml
kubectl rollout status statefulset/postgres
```

> **Storage class:** `volumeClaimTemplates` does not specify a `storageClassName`, so it uses the
> cluster's default storage class. If no default storage class exists, create a PVC manually or
> specify `storageClassName` in `postgres.yaml`.
>
> **Production:** Replace the in-cluster PostgreSQL with a managed database service
> (AWS RDS, Google CloudSQL, Azure Database for PostgreSQL, etc.). Update the `DATABASE_URL`
> value in the `control-plane-secrets` Secret accordingly — the rest of the deployment is
> unchanged. The `postgres.yaml` manifest can be omitted entirely in production.

## 4. Apply Control-Plane and Web Manifests

```bash
# Apply the Secret and Deployment/Service for the control-plane
kubectl apply -f deploy/k8s/control-plane.yaml

# Apply the Deployment/Service for the web frontend
kubectl apply -f deploy/k8s/web.yaml
```

## 5. Production Secrets

The `control-plane-secrets` Secret in `control-plane.yaml` uses `stringData` with placeholder values.
For production, replace it with a proper secret management approach:

```bash
# Option A: kubectl create secret (imperative, keep out of git)
kubectl create secret generic control-plane-secrets \
  --from-literal=LIVEKIT_API_KEY=<key> \
  --from-literal=LIVEKIT_API_SECRET=<secret> \
  --from-literal=AUTH_USERS="alice:password1,bob:password2"

# Option B: SealedSecrets (Bitnami) – encrypt the secret and commit the SealedSecret CRD.
# Option C: External Secrets Operator – pull from AWS Secrets Manager / Vault / GCP Secret Manager.
```

## 6. Ingress and TLS (WSS)

LiveKit WebRTC requires a secure WebSocket connection (`wss://`). Configure an Ingress with TLS:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: super-meeting
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/proxy-read-timeout: "3600"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "3600"
spec:
  tls:
    - hosts:
        - meet.example.com
      secretName: super-meeting-tls
  rules:
    - host: meet.example.com
      http:
        paths:
          - path: /api
            pathType: Prefix
            backend:
              service:
                name: control-plane
                port: { number: 8080 }
          - path: /
            pathType: Prefix
            backend:
              service:
                name: web
                port: { number: 80 }
```

Install [cert-manager](https://cert-manager.io/docs/installation/) to automate TLS certificate issuance.

## 7. Frontend VITE_* Environment Variables

The web image proxies all `/api/*` traffic to the `control-plane` Kubernetes Service via nginx, so
**`VITE_API_BASE` is no longer required at build time** — API calls are origin-relative and nginx
handles the routing. Only `VITE_LIVEKIT_URL` must be set at build time because the browser connects
directly to the LiveKit server via WebSocket (not proxied).

```bash
docker build \
  --build-arg VITE_LIVEKIT_URL=wss://livekit.example.com \
  -t super-meeting/web:prod .
```

> `VITE_API_BASE` defaults to an empty string (origin-relative). Pass it only if you need to
> override the proxy behaviour (e.g., pointing at a different control-plane host).

For runtime injection of `VITE_LIVEKIT_URL` without rebuilding, serve a `/env.js` file from a
ConfigMap-mounted file that sets `window.__ENV__`, and read it in `src/config.ts` at runtime
instead of `import.meta.env`.

## 8. LiveKit UDP Port Range

The Helm values expose UDP ports 50000–60000 for RTC media. Ensure your cloud provider's firewall/security
group allows inbound UDP traffic on this range to the LiveKit node(s).
