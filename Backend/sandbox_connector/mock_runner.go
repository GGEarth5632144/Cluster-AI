// (สะพานเชื่อมภายนอก): ทำหน้าที่ไปโหลดไฟล์จำลอง (mock_error.json) จากโฟลเดอร์ Sandbox และทำหน้าที่จำลองการรันตรวจสอบโค้ด (Dry-Run)
package sandbox_connector

import (
	"encoding/json"
	"fmt"
	"os"

	"custer-ai-backend/models"
)

// LoadMockAlert ทำหน้าที่อ่านไฟล์ Mock Error จากโฟลเดอร์ Sandbox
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

// SimulateDryRun จำลองการทดสอบรันโค้ดหรือคอมไพล์ใน Sandbox
func SimulateDryRun(proposedFix string) string {
	// ในระบบจริง ส่วนนี้จะทำการเขียนโค้ดลงไฟล์ชั่วคราวแล้วสั่ง go test หรือ go build
	// สำหรับตอนนี้ใช้การจำลองผลลัพธ์ความสำเร็จ
	return "stdout: compiled successfully, 0 errors, 0 warnings"
}