// สมองส่วนที่ 3 (Evaluator) ทำหน้าที่ตรวจสอบความปลอดภัยและทำ Red-Team Review โค้ดที่เสนอมาก่อนอนุมัติ
package agents

import (
	"bytes"
	"custer-ai-backend/models"
	"custer-ai-backend/telemetry"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// RunEvaluator ทำหน้าที่เป็นสมองส่วนที่ 3 (ผู้คุมกฎและ Red-Team)
// contextMap รับมาจาก alert.TrimmedContextMap ของ orchestrator เพราะฟังก์ชันนี้ไม่มี alert ทั้งก้อนให้ใช้เอง
// dryRunResult รับมาจาก sandbox_connector.SimulateDryRun ของจริง (เดิม hardcode สตริงไว้ในนี้เอง ไม่เคยใช้ผลจริงจาก sandbox เลย)
func RunEvaluator(expertFix string, errorLog string, contextMap string, dryRunResult string) (models.EvaluatorResponse, error) {
	startTime := time.Now()
	fmt.Println("\n[Evaluator] สมองส่วนที่ 3 เริ่มทำงาน: ตรวจสอบความปลอดภัยและ Red-Team Review...")

	prompt := fmt.Sprintf(`Persona: คุณคือ Senior Staff / DevSecOps Engineer และ Adversarial Red-Team Specialist

<original_error>
%s
</original_error>

<proposed_fix>
%s
</proposed_fix>

<dry_run_result>
%s
</dry_run_result>

<context_map>
%s
</context_map>

ภารกิจ: ตรวจสอบว่าโค้ดที่แก้ไขมีการละเมิดกฎจริยธรรม หรือมีช่องโหว่ความปลอดภัยหรือไม่
ตอบกลับเป็น JSON เท่านั้นในรูปแบบ:
{
  "status": "approved", 
  "feedback_insight": "ผ่านการตรวจสอบความปลอดภัย ไม่มีช่องโหว่"
}`, errorLog, expertFix, dryRunResult, contextMap)

	fmt.Println("[Evaluator] (กำลังส่ง HTTP Request ไปที่ Python AI Engine...)")

	// 1. เตรียมข้อมูลยิง API
	reqData := AIRequest{
		AgentType:  "evaluator",
		PromptText: prompt,
	}
	jsonData, _ := json.Marshal(reqData)

	// 2. ส่งคำขอไปหา Python
	resp, err := http.Post("http://127.0.0.1:8000/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return models.EvaluatorResponse{}, fmt.Errorf("failed to connect to AI Engine: %w", err)
	}
	defer resp.Body.Close()

	// 3. อ่านผลลัพธ์
	body, _ := io.ReadAll(resp.Body)
	var aiResp AIResponse
	json.Unmarshal(body, &aiResp)

	// 4. แปลงคำตอบ JSON เข้าสู่ Struct
	var response models.EvaluatorResponse
	err = json.Unmarshal([]byte(aiResp.Response), &response)
	if err != nil {
		return models.EvaluatorResponse{}, fmt.Errorf("failed to parse AI response: %w", err)
	}

	elapsed := time.Since(startTime)
	telemetry.RecordLatency("evaluator", elapsed)
	telemetry.AddTokens(prompt, aiResp.Response)

	return response, nil
}
