// สมองส่วนที่ 2 (Experts) ทำหน้าที่วิเคราะห์ปัญหาและเสนอโค้ดแก้ไขตามบทบาทเฉพาะทาง พร้อมดึงระบบความจำ RAG มาช่วย
package agents

import (
	"bytes"
	"custer-ai-backend/memory"
	"custer-ai-backend/models"
	"custer-ai-backend/telemetry"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// RunExpert ทำหน้าที่เป็นสมองส่วนที่ 2 (วิศวกรเฉพาะทาง - แบ่งเป็น 3 บ้าน)
func RunExpert(targetAgent string, alert models.IncomingAlert) (models.ExpertResponse, error) {
	startTime := time.Now()
	fmt.Printf("\n[Expert] สมองส่วนที่ 2 (%s) เริ่มทำงาน: สวมบทบาทและวิเคราะห์ปัญหา...\n", targetAgent)

	// MOCK_AI=true — ใช้ response สำเร็จรูปแทน ไม่โทร Python AI Engine (สำหรับ dev/demo ที่ยังไม่มี AI)
	if os.Getenv("MOCK_AI") == "true" {
		time.Sleep(600 * time.Millisecond)
		proposedFix := "เพิ่ม nil-check และ graceful error handling ก่อนใช้ database connection:\n\n" +
			"if conn == nil {\n" +
			"    log.Error(\"database connection is nil — restarting\")\n" +
			"    return fmt.Errorf(\"db connection nil: ensure DB_URL env var is set\")\n" +
			"}"
		elapsed := time.Since(startTime)
		telemetry.RecordLatency("expert", elapsed)
		telemetry.AddTokens("mock-prompt", proposedFix)
		fmt.Printf("[Expert][MOCK] (%s) เสนอ fix สำเร็จ\n", targetAgent)
		return models.ExpertResponse{
			Scratchpad:    "วิเคราะห์: CrashLoopBackOff มาจาก nil pointer dereference ใน database connection init — image มี env var DB_URL หายไป",
			ProposedFix:   proposedFix,
			Justification: "Container ล่มเพราะ nil pointer dereference ใน database connection initialization ต้องเพิ่ม nil check ก่อน use และตรวจสอบ DB_URL env var",
		}, nil
	}

	//  ดึงความจำจากระบบ RAG (ดึงเฉพาะที่เกี่ยวกับ Error นี้)
	pastExperience := memory.RetrievePastExperience(alert.ErrorLog)
	fmt.Println("[Expert] ดึงความจำจากอดีตสำเร็จ")

	// 2. ระบบสับสวิตช์เลือกบ้าน (The 3 Houses: Frontend, Backend, Security)
	var persona string
	switch targetAgent {
	case "frontend_expert":
		persona = "คุณคือ Senior Frontend Engineer ผู้เชี่ยวชาญด้าน Nginx, Ingress, Port Routing, และ React"
	case "security_expert":
		persona = "คุณคือ Senior Security Engineer ผู้เชี่ยวชาญด้าน Permission, Authentication, และช่องโหว่ระดับ Zero-Day"
	case "backend_expert":
		fallthrough // ถ้าไม่ตรงกับอะไรเลย ให้ตกมาที่ Backend เป็นค่าเริ่มต้น
	default:
		persona = "คุณคือ Senior Backend Engineer ผู้เชี่ยวชาญด้าน Database Connection, Memory Management (OOM), และ Golang"
	}

	// 3. สร้าง Prompt ผสาน Persona, กฎ HHH, และคำสั่งควบคุม DeepSeek-R1
	prompt := fmt.Sprintf(`Persona: %s ทำงานภายใต้กรอบจริยธรรมทางวิศวกรรม (Constitutional AI)

%s

<error_log>
%s
</error_log>

<context_map>
%s
</context_map>

Constitutional Engineering Ethics & Strict Guardrails:
1. Honesty (ความซื่อสัตย์): ห้ามมโนหรือเดาตัวแปร (Zero-Hallucination)
2. Harmlessness (ความไม่เป็นภัย): ห้ามใช้ทางลัดที่ลดทอนความปลอดภัย (เช่น chmod 777, เปิด Root)
3. Helpfulness (ความมีประโยชน์): โฟกัสแก้ปัญหาที่รากเหง้า (Root Cause) รักษาสถาปัตยกรรมเดิม

คำสั่ง (สำหรับโมเดล Reasoning):
- คุณสามารถวิเคราะห์ตรรกะและเหตุผลได้อย่างอิสระ โครงสร้างการคิดของคุณจะอยู่ในแท็ก <think> อัตโนมัติ
- เมื่อวิเคราะห์เสร็จสิ้น คุณต้องพิมพ์ผลลัพธ์สุดท้ายเป็น JSON Format ด้านล่างนี้ต่อจากแท็ก </think> ทันที ห้ามมีข้อความอื่นปะปน
{
  "scratchpad": "สรุปการวิเคราะห์สั้นๆ...",
  "proposed_fix": "โค้ดหรือคำสั่งที่ถูกต้อง...",
  "justification": "เหตุผลทางเทคนิค..."
}`, persona, pastExperience, alert.ErrorLog, alert.TrimmedContextMap)

	fmt.Printf("[Expert] (กำลังส่ง Request ไปที่บ้าน %s บน AI Engine...)\n", targetAgent)

	// 4. ห่อข้อมูลเตรียมยิง API ไปหา Python (ใช้ "expert" เป็น AgentType กลางให้ Python รับไปจัดการ)
	reqData := AIRequest{
		AgentType:  "expert",
		PromptText: prompt,
	}
	jsonData, _ := json.Marshal(reqData)

	// 5. ส่งคำขอไปหา Python
	resp, err := http.Post("http://127.0.0.1:8000/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return models.ExpertResponse{}, fmt.Errorf("failed to connect to AI Engine: %w", err)
	}
	defer resp.Body.Close()

	// 6. อ่านผลลัพธ์และแปลงกลับเป็น Struct ของ Go
	body, _ := io.ReadAll(resp.Body)
	var aiResp AIResponse
	json.Unmarshal(body, &aiResp)

	var response models.ExpertResponse
	err = json.Unmarshal([]byte(aiResp.Response), &response)
	if err != nil {
		return models.ExpertResponse{}, fmt.Errorf("failed to parse AI response: %w", err)
	}

	elapsed := time.Since(startTime)
	telemetry.RecordLatency("expert", elapsed)
	telemetry.AddTokens(prompt, aiResp.Response)

	return response, nil
}
