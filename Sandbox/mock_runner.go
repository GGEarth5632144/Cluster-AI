package sandbox

import (
	"context"
	"strings"
)

// MockRunner จำลอง Docker ทั้งหมดด้วยข้อมูลที่มีรูปหน้าตาเหมือน docker inspect จริงเป๊ะ (ไม่ใช่ struct
// ที่สร้างขึ้นมาเองลอยๆ) — เพื่อพิสูจน์ว่าโค้ด parse ใน Inspect()/Run() แปลง JSON ดิบแบบที่ Docker จริงให้มา
// ได้ถูกต้องจริง โดยไม่ต้องมี Docker daemon เลยสักตัว ใช้ได้ทั้งตอนเทสต์ (run_test.go) และตอน demo ผ่าน HTTP จริง
// (เลือกด้วย SANDBOX_MODE=mock ใน cmd/server — ดู README หรือ AI_INTEGRATION.md)
type MockRunner struct{}

func NewMockRunner() *MockRunner { return &MockRunner{} }

func (m *MockRunner) Pull(ctx context.Context, image string) error {
	return nil // mock: ถือว่า pull สำเร็จเสมอ ไม่แตะ network จริง
}

// frontendFixture = docker inspect ของ image หน้าบ้านทั่วไป (ไม่มี secret, expose port เดียว, รันผ่านปกติ)
const frontendFixture = `[
  {
    "Id": "sha256:c9b2e5e3c4b1af1e9d7c3a2b1f0e9d8c7b6a5f4e3d2c1b0a9f8e7d6c5b4a3f2e",
    "RepoTags": ["myorg/frontend:latest"],
    "Config": {
      "Env": [
        "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
        "NODE_ENV=production",
        "PORT=3000"
      ],
      "Cmd": ["node", "server.js"],
      "Entrypoint": null,
      "ExposedPorts": { "3000/tcp": {} },
      "WorkingDir": "/app",
      "Labels": { "maintainer": "team@example.com" }
    }
  }
]`

// backendFixture = docker inspect ของ image หลังบ้านที่มี secret จริงๆ ปนอยู่ใน Env (ทดสอบ redact เต็มสาย)
const backendFixture = `[
  {
    "Id": "sha256:9f8a7b6c5d4e3f2a1b0c9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a3b2c1d0e9f8a",
    "RepoTags": ["myorg/api-backend:latest"],
    "Config": {
      "Env": [
        "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
        "NODE_ENV=production",
        "PORT=8080",
        "DATABASE_URL=postgres://user:pass@db:5432/app",
        "STRIPE_API_KEY=sk_live_abcdef123456",
        "JWT_SECRET=supersecretvalue"
      ],
      "Cmd": null,
      "Entrypoint": ["./server"],
      "ExposedPorts": { "8080/tcp": {} },
      "WorkingDir": "/app",
      "Labels": {}
    }
  }
]`

// Inspect เลือก fixture ตามชื่อ image — ชื่อมี "backend"/"api" ให้ fixture ที่มี secret + จะพังตอนรัน,
// นอกนั้นให้ fixture หน้าบ้านที่รันผ่านปกติ (deterministic ตั้งใจ ไม่ random เพื่อให้ demo ซ้ำได้ผลเดิมทุกครั้ง)
func (m *MockRunner) Inspect(ctx context.Context, image string) ([]byte, error) {
	if isBackendLike(image) {
		return []byte(backendFixture), nil
	}
	return []byte(frontendFixture), nil
}

// RunContainer จำลองผลการรันจริง — backend-like image จำลอง "ต่อ DB ไม่ได้" (บั๊กที่พบบ่อยจริงตอน deploy
// รอบแรก) ส่วนอื่นถือว่ารันผ่านปกติ ไม่มี error เลย
func (m *MockRunner) RunContainer(ctx context.Context, image string, envArgs []string) (ContainerResult, error) {
	if isBackendLike(image) {
		return ContainerResult{
			ExitCode: 1,
			Stderr: "Error: connect ECONNREFUSED 127.0.0.1:5432\n" +
				"    at TCPConnectWrap.afterConnect [as oncomplete] (node:net:1595:16)\n" +
				"panic: failed to connect to database after 3 retries",
		}, nil
	}
	return ContainerResult{ExitCode: 0}, nil
}

func isBackendLike(image string) bool {
	lower := strings.ToLower(image)
	return strings.Contains(lower, "backend") || strings.Contains(lower, "api")
}
