// (สถานะเดียวกับก่อนหน้า): ตัวจำลอง sandbox สำหรับ dev/demo — ยังไม่แตะ K8s จริง
package sandbox_connector

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"custer-ai-backend/models"
)

// LoadMockAlert โหลดข้อมูล Mock Error จากไฟล์ในโฟลเดอร์ Sandbox — ใช้กับ cmd/demo (flow แบบ CLI ครั้งเดียวจบ) เท่านั้น
// flow แบบ HTTP (cmd/server) ไม่ใช้ฟังก์ชันนี้ เพราะ Caesar-Cluster ส่ง image/cpu/ram มาทาง request โดยตรงอยู่แล้ว
func LoadMockAlert(filePath string) (models.IncomingAlert, error) {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return models.IncomingAlert{}, fmt.Errorf("failed to read sandbox file: %w", err)
	}

	var alert models.IncomingAlert
	err = json.Unmarshal(fileData, &alert)
	if err != nil {
		return models.IncomingAlert{}, fmt.Errorf("failed to parse sandbox json: %w", err)
	}

	return alert, nil
}

// MockSandboxRunner = ตัวจำลอง sandbox ที่ใช้งานจริงตอนนี้ (SANDBOX_RUNNER != "kubernetes") — ไม่แตะ cluster จริง
//
// พฤติกรรม: จำลองว่า "รอบแรกที่เจอ image+cpu+ram ชุดนี้ deploy แล้วพังเสมอ" (สถานการณ์จริงที่พบบ่อยเวลา deploy ครั้งแรก)
// เพื่อให้ orchestrator เดินตาม flow เต็มรูปแบบ (Router -> Expert -> Evaluator) ทุกครั้งที่ทดสอบ แทนที่จะ
// auto-approve เงียบๆ จนไม่มีทางเห็นว่า AI loop ทำงานจริงไหม — รอบถัดไป (หลัง Expert เสนอ fix แล้ว) ถือว่าผ่าน
type MockSandboxRunner struct {
	mu   sync.Mutex
	seen map[string]bool // key ของ (image, cpu, ram) ที่เคยจำลอง error ไปแล้วในรอบแรก
}

// NewMockSandboxRunner สร้าง mock runner ตัวใหม่ — ถูกเลือกใช้ใน cmd/server/main.go เป็นค่า default
func NewMockSandboxRunner() *MockSandboxRunner {
	return &MockSandboxRunner{seen: make(map[string]bool)}
}

// RunAndCapture จำลองการทดลองรัน image ใน sandbox
// data flow: รับ image/cpu/ram จาก orchestrator.RunReviewJob -> เช็คว่าเคยเจอ key นี้มาก่อนไหม
// -> ไม่เคย (รอบแรก) จำลอง error แบบ CrashLoopBackOff กลับไป -> เคยแล้ว (มาจากรอบ retry หลัง fix) คืนค่าว่าง = ผ่าน
func (m *MockSandboxRunner) RunAndCapture(ctx context.Context, image string, cpuMilli, ramMB int) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(300 * time.Millisecond): // จำลองว่าใช้เวลาจริงในการรอ pod ขึ้น
	}

	key := fmt.Sprintf("%s|%d|%d", image, cpuMilli, ramMB)
	m.mu.Lock()
	firstTime := !m.seen[key]
	m.seen[key] = true
	m.mu.Unlock()

	if firstTime {
		return fmt.Sprintf(
			"CrashLoopBackOff: container for image %q exited with code 1\n"+
				"panic: runtime error: invalid memory address or nil pointer dereference\n"+
				"[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x0]", image,
		), nil
	}
	return "", nil
}

// SimulateDryRun จำลองการทดสอบ ProposedFix ก่อนส่งให้ Evaluator ตรวจต่อ
func (m *MockSandboxRunner) SimulateDryRun(ctx context.Context, proposedFix string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	if strings.TrimSpace(proposedFix) == "" {
		return "stdout: nothing to verify (empty fix)", nil
	}
	return "stdout: compiled successfully, 0 errors, 0 warnings", nil
}
