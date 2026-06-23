# Core Meeting — Phase-1 E2E Verification

**Date:** 2026-06-23  
**Verifier:** Claude (Task 11 automation)  
**Environment:** macOS Darwin 25.3.0 · Go 1.26 · Node 23  
**Result summary:** All automatable checks PASSED. Manual browser call and lk load-test NOT RUN (reasons documented below).

---

## 1. Infrastructure — LiveKit + Redis

**Command:**
```
docker compose -f deploy/dev/docker-compose.yaml ps
```

**Captured output:**
```
NAME            IMAGE                           STATUS
dev-livekit-1   livekit/livekit-server:latest   Up About an hour
dev-redis-1     redis:7-alpine                  Up About an hour
```

**Ports confirmed:** LiveKit `:7880`/`:7881`, Redis `:6379`.

**Result: PASS**

---

## 2. Control-Plane Startup

**Command:**
```bash
cd control-plane
set -a; source ../deploy/dev/.env; set +a
AUTH_USERS="alice:wonderland,bob:builder" go run ./cmd/server &
```

**Captured log line:**
```
{"time":"2026-06-23T10:56:19.513726+09:00","level":"INFO","msg":"listening","addr":":8080"}
```

**Result: PASS** — server listening on `:8080` within ~5 s.

---

## 3. API Smoke Tests

All four tests run sequentially after server was confirmed listening.

### 3a. Valid login

```bash
curl -fsS -XPOST localhost:8080/api/login \
  -H 'content-type: application/json' \
  -d '{"username":"alice","password":"wonderland"}'
```

**Response:**
```json
{"identity":"alice"}
```

**Expected:** `{"identity":"alice"}` ✅

---

### 3b. Bad credentials → 401

```bash
curl -sS -o /dev/null -w '%{http_code}' \
  -XPOST localhost:8080/api/login \
  -H 'content-type: application/json' \
  -d '{"username":"alice","password":"wrong"}'
```

**Response:** HTTP `401`

**Expected:** `401` ✅

---

### 3c. Create room

```bash
curl -fsS -XPOST localhost:8080/api/rooms \
  -H 'content-type: application/json' \
  -d '{"name":"daily"}'
```

**Response:**
```json
{"name":"daily","type":"interactive"}
```

**Expected:** `{"name":"daily","type":"interactive"}` ✅

---

### 3d. Issue token

```bash
curl -fsS -XPOST localhost:8080/api/rooms/daily/token \
  -H 'content-type: application/json' \
  -d '{"identity":"alice"}'
```

**Response (abbreviated):**
```json
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.<payload>.<sig>"}
```

Full token:
```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3ODIxODMzODksImlkZW50aXR5IjoiYWxpY2UiLCJpc3MiOiJkZXZrZXkiLCJuYmYiOjE3ODIxNzk3ODksInN1YiI6ImFsaWNlIiwidmlkZW8iOnsicm9vbSI6ImRhaWx5Iiwicm9vbUpvaW4iOnRydWV9fQ.UqF_ty93893G9inCl5ELzeZAwzzEf0rWhNadxoEzEe4
```

**Expected:** non-empty JWT ✅

---

## 4. Token Validity

**lk CLI availability check:**
```bash
which lk   # → lk not found
```

`lk` is **not installed** in this environment. Live room join was not tested via CLI.

**Fallback — JWT payload decode (base64):**

Decoded payload:
```json
{
    "exp": 1782183389,
    "identity": "alice",
    "iss": "devkey",
    "nbf": 1782179789,
    "sub": "alice",
    "video": {
        "room": "daily",
        "roomJoin": true
    }
}
```

**Analysis:**
- `iss` = `devkey` (matches `LIVEKIT_API_KEY`)
- `video.roomJoin` = `true` — correct LiveKit join grant
- `video.room` = `"daily"` — correct room scoping
- Token validity window: 1 hour (exp − nbf = 3600 s)
- Signature present (third segment) and generated with HMAC-SHA256

The token has the correct structure and claims for LiveKit room join authorization. A live join test (connecting an actual WebRTC participant) requires either the `lk` CLI or a browser.

**Result: STRUCTURAL PASS** (live-join not verified — see coverage gaps)

---

## 5. Frontend Production Build

**Command:**
```bash
cd web && npm run build
```

**Captured output:**
```
> web@0.0.0 build
> tsc -b && vite build

vite v8.0.16 building client environment for production...
✓ 27 modules transformed.
dist/index.html                   0.45 kB │ gzip:   0.28 kB
dist/assets/index-Civstfit.css   21.02 kB │ gzip:   4.79 kB
dist/assets/index-jDVfAZEQ.js   785.28 kB │ gzip: 220.34 kB
✓ built in 229ms
```

TypeScript compilation passed with zero errors. Vite production bundle generated successfully.

**Note:** Build emits a chunk-size warning (785 kB JS bundle > 500 kB threshold). This is informational only and does not affect functionality; it can be addressed with code-splitting (dynamic `import()`) if desired.

**Result: PASS**

---

## 6. Load Test — NOT RUN

**Reason:** `lk` CLI is not installed in this environment (`which lk` → not found).

**Command that would be run (for future execution once lk is installed):**
```bash
lk load-test \
  --url ws://localhost:7880 \
  --api-key devkey \
  --api-secret devsecret-at-least-32-chars-long-xxxxx \
  --room daily \
  --video-publishers 5 \
  --subscribers 45
```

**Installation instructions:**
```bash
# macOS
brew install livekit/homebrew-livekit/lk
# or download from https://github.com/livekit/livekit-cli/releases
```

---

## 7. Manual Test Steps (Cannot Be Automated)

The following tests require a human with a browser and are **NOT** automated here.

### 7a. Two-Browser Video/Audio Call

1. Ensure the full stack is running:
   ```bash
   # Terminal 1 — infrastructure (if not already up)
   cd deploy/dev && docker compose up -d

   # Terminal 2 — control-plane
   cd control-plane
   set -a; source ../deploy/dev/.env; set +a
   AUTH_USERS="alice:wonderland,bob:builder" go run ./cmd/server

   # Terminal 3 — frontend dev server
   cd web && cp .env.example .env && npm run dev
   ```
2. Open `http://localhost:5173` in Browser Tab 1. Log in as `alice` / `wonderland`. Join room `daily`.
3. Open `http://localhost:5173` in a **private/incognito** Browser Tab 2. Log in as `bob` / `builder`. Join room `daily`.
4. **Expected:** Both tabs show the remote participant's video and audio stream.
5. In one tab, click "Share Screen". **Expected:** screen share track appears in the other tab.

### 7b. Acceptance Criteria Checklist

| Check | How to verify |
|-------|--------------|
| Login UI works | Step 2 above — form accepts credentials, redirects to lobby |
| Room join | Both participants show "connected" status in UI |
| Bidirectional audio/video | Each participant's camera/mic stream visible in the other tab |
| Screen share | Share Screen button → other tab shows the shared screen |
| Room type = `interactive` | Confirmed by API smoke test 3c above |
| Disconnect gracefully | Close one tab → other tab shows participant left |

---

## 8. Coverage Gaps and Limitations

| Gap | Reason | When to address |
|-----|--------|-----------------|
| Live WebRTC join (lk CLI) | `lk` not installed | Install lk and re-run step 4 |
| Load test (50 participants) | `lk` not installed | Install lk; also note: 50+ concurrent streams on a laptop may hit CPU/bandwidth limits |
| K8s production deploy | No K8s cluster in local dev env | Phase 2 — deploy to cluster and re-verify |
| Two-browser video/audio call | Requires human + browser; cannot be scripted in CLI | Run manually per Section 7 |
| Screen share | Same as above | Manual |
| Persistent room storage | Not implemented (in-memory only in Phase 1) | Phase 2 — PostgreSQL |
| Auth (SSO/OIDC) | Static user list only (Phase 1 scope) | Phase 2 |

---

## Summary

| Step | Result |
|------|--------|
| Stack up (LiveKit + Redis) | ✅ PASS |
| Control-plane starts | ✅ PASS |
| Login → `{"identity":"alice"}` | ✅ PASS |
| Bad creds → 401 | ✅ PASS |
| Create room → `{"name":"daily","type":"interactive"}` | ✅ PASS |
| Issue token → JWT with `video.roomJoin=true` | ✅ PASS |
| JWT structure / grants | ✅ PASS (structural; live-join not tested) |
| Frontend `npm run build` | ✅ PASS |
| lk load-test | ⏭ NOT RUN (`lk` not installed) |
| Two-browser call | ⏭ NOT RUN (manual; requires browser) |
