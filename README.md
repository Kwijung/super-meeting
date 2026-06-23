# Super Meeting

자체 호스팅 비디오 컨퍼런싱 플랫폼 (LiveKit SFU + Go 컨트롤 플레인 + React 프론트엔드)

## 모노레포 구조

```
.
├── deploy/          # 인프라 설정
│   └── dev/         # 로컬 개발 환경
├── control-plane/   # Go 컨트롤 플레인
└── web/             # React 프론트엔드
```

## 로컬 개발 시작

### 사전 요구사항
- Docker & Docker Compose (v2 이상)

### LiveKit + Redis 기동

```bash
cd deploy/dev
cp .env.example .env
docker compose up -d
```

이 명령어는 다음을 실행합니다:
- **LiveKit 서버**: `ws://localhost:7880` (WebSocket) / `http://localhost:7880` (HTTP)
- **Redis**: `localhost:6379`
- **RTC 미디어**: Host UDP 포트 52000-52100 (WebRTC ICE 후보자용, 기본값 50000-50100에서 로컬 충돌 회피 조정됨)

### 인프라 상태 확인

```bash
docker compose ps
```

두 개의 컨테이너 (`livekit`, `redis`)가 `running` 상태여야 합니다.

### 개발 API 자격증명

`.env` 파일의 환경 변수:
- `LIVEKIT_URL`: `ws://localhost:7880`
- `LIVEKIT_API_KEY`: `devkey`
- `LIVEKIT_API_SECRET`: `devsecret-at-least-32-chars-long-xxxxx`

### 인프라 정지

```bash
docker compose down
```

## 다음 단계

- **컨트롤 플레인**: `control-plane/` 에서 Go 백엔드 구현
- **웹 프론트엔드**: `web/` 에서 React UI 구현
