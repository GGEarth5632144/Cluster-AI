// จุดเริ่มต้นสำหรับรัน workflow แบบ CLI ครั้งเดียวจบ (ใช้ไฟล์ mock ใน Sandbox/) — มีไว้ทดสอบ pipeline เร็วๆ
// โดยไม่ต้องเปิด HTTP server หรือยิง curl เอง ของจริงที่ Caesar-Cluster คุยด้วยคือ cmd/server แทน
//
// รัน: cd Backend && go run ./cmd/demo
package main

import (
	"fmt"
	"log"

	"custer-ai-backend/orchestrator"
)

func main() {
	fmt.Println("--- Starting Custer AI System (Demo/CLI mode) ---")

	mockFilePath := "../Sandbox/mock_error.json"

	err := orchestrator.RunWorkflow(mockFilePath)
	if err != nil {
		log.Fatalf("Workflow execution failed: %v", err)
	}

	fmt.Println("--- Pipeline Completed Successfully ---")
}
