// จุดเริ่มต้นของ Cluster-AI ตัวจริงที่ Caesar-Cluster เรียกใช้ — เปิด HTTP server ค้างไว้รอรับคำขอตรวจ/แก้
// (ต่างจาก cmd/demo ที่รันครั้งเดียวจบแล้วออก — อันนี้เป็น service ถาวรตามที่ต้องคุยกับ Caesar-Cluster แบบ async)
//
// รัน: cd Backend && go run ./cmd/server   (ต้องรันจาก Backend/ เพราะ memory/preflight ยังอ้าง path แบบ ../Sandbox/... อยู่)
//
// SANDBOX_MODE ควบคุมว่า POST /api/deploy จะทดสอบด้วย Docker จริงหรือ mock (fixture สมจริง ไม่แตะ Docker เลย):
//
//	unset หรือ "mock"  — ใช้ sandbox.MockRunner (ค่า default — ใช้ demo/ทดสอบได้ทันทีแม้เครื่องไม่มี Docker)
//	"docker"            — ใช้ sandbox.DockerRunner (ของจริง ต้องมี Docker daemon ให้คุยด้วย)
package main

import (
	"log"
	"os"

	"custer-ai-backend/sandbox_connector"
	"custer-ai-backend/server"
	"custer-ai-backend/store"

	sandbox "custer-ai-sandbox"
)

func main() {
	log.Println("--- Starting Custer AI Engine (HTTP Server) ---")

	// TODO: เปลี่ยนเป็น sandbox_connector.NewK8sSandboxRunner(kubeConfig) เมื่อ implement เสร็จและมี cluster จริงให้ต่อ
	reviewRunner := sandbox_connector.NewMockSandboxRunner()
	reviewStore := store.New()

	deployRunner := selectDeployRunner()

	srv := server.New(reviewStore, reviewRunner, deployRunner)
	log.Printf("listening on %s (Caesar-Cluster ควรตั้ง CLUSTER_AI_URL ชี้มาที่นี่)\n", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func selectDeployRunner() sandbox.Runner {
	if os.Getenv("SANDBOX_MODE") == "docker" {
		log.Println("[Sandbox] SANDBOX_MODE=docker — ใช้ Docker จริง (ต้องมี Docker daemon ให้คุยด้วย)")
		return sandbox.DockerRunner{}
	}
	log.Println("[Sandbox] SANDBOX_MODE=mock (default) — ใช้ fixture จำลอง ไม่แตะ Docker เลย")
	return sandbox.NewMockRunner()
}
