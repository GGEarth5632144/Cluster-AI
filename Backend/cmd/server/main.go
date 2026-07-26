// จุดเริ่มต้นของ Cluster-AI ตัวจริงที่ Caesar-Cluster เรียกใช้ — เปิด HTTP server ค้างไว้รอรับคำขอตรวจ/แก้
// (ต่างจาก cmd/demo ที่รันครั้งเดียวจบแล้วออก — อันนี้เป็น service ถาวรตามที่ต้องคุยกับ Caesar-Cluster แบบ async)
//
// รัน: cd Backend && go run ./cmd/server   (ต้องรันจาก Backend/ เพราะ memory/preflight ยังอ้าง path แบบ ../Sandbox/... อยู่)
package main

import (
	"log"

	"custer-ai-backend/sandbox_connector"
	"custer-ai-backend/server"
	"custer-ai-backend/store"
)

func main() {
	log.Println("--- Starting Custer AI Engine (HTTP Server) ---")

	// TODO: เปลี่ยนเป็น sandbox_connector.NewK8sSandboxRunner(kubeConfig) เมื่อ implement เสร็จและมี cluster จริงให้ต่อ
	runner := sandbox_connector.NewMockSandboxRunner()
	reviewStore := store.New()

	srv := server.New(reviewStore, runner)
	log.Printf("listening on %s (Caesar-Cluster ควรตั้ง CLUSTER_AI_URL ชี้มาที่นี่)\n", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
