// สมองส่วนที่ 1 (Router) ทำหน้าที่คัดแยกประเภท Error และส่งต่อไปยังผู้เชี่ยวชาญเฉพาะทางที่เหมาะสม
package agents

import (
	"bytes"
	"custer-ai-backend/models"
	"custer-ai-backend/telemetry"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// aiEngineEndpoint คืน URL ของ /generate endpoint บน Python AI Engine
// ตั้งค่าผ่าน AI_ENGINE_URL env var (เช่น http://192.168.1.50:8000 สำหรับ AGX Orin)
// ถ้าไม่ตั้งจะ fallback เป็น localhost:8000 (dev mode)
func aiEngineEndpoint() string {
	base := os.Getenv("AI_ENGINE_URL")
	if base == "" {
		base = "http://127.0.0.1:8000"
	}
	return strings.TrimSuffix(base, "/") + "/generate"
}

// โครงสร้างสำหรับส่งไปให้ Python AI Engine
type AIRequest struct {
	AgentType  string `json:"agent_type"`
	PromptText string `json:"prompt_text"`
}

// โครงสร้างสำหรับรับคำตอบจาก Python AI Engine
type AIResponse struct {
	Response string `json:"response"`
}

func RunRouter(alert models.IncomingAlert) (models.RouterResponse, error) {
	startTime := time.Now()
	fmt.Println("\n[Router] สมองส่วนที่ 1 เริ่มทำงาน: กำลังเตรียม Prompt สำหรับคัดแยก Error...")

	// MOCK_AI=true — ใช้ response สำเร็จรูปแทน ไม่โทร Python AI Engine (สำหรับ dev/demo ที่ยังไม่มี AI)
	if os.Getenv("MOCK_AI") == "true" {
		time.Sleep(250 * time.Millisecond)
		telemetry.RecordLatency("router", time.Since(startTime))
		fmt.Println("[Router][MOCK] คัดแยก Error เรียบร้อย → backend_expert")
		return models.RouterResponse{TargetAgent: "backend_expert"}, nil
	}

	prompt := fmt.Sprintf(`Persona: คุณคือระบบ Triage Router อัตโนมัติ หน้าที่เดียวคือคัดแยก Log และ Error อย่างรวดเร็วและแม่นยำ

<examples>
Input: Error: "panic: runtime error: invalid memory address or nil pointer dereference"
Output: { "target_agent": "backend_expert" }

Input: Error: "MongoTimeoutError: Server selection timed out after 30000 ms"
Output: { "target_agent": "database_expert" }
</examples>

<error_log>
%s
</error_log>

<context_map>
%s
</context_map>

วิเคราะห์ Error ด้านบนและส่งมอบงานให้ Agent ที่เหมาะสม
ตอบกลับเป็น JSON เท่านั้น ห้ามมีข้อความอารัมภบท:`, alert.ErrorLog, alert.TrimmedContextMap)

	fmt.Println("[Router] 🚀 (กำลังส่ง HTTP Request ไปที่ Python AI Engine...)")

	// 1. ห่อข้อมูลเตรียมส่งไป Python
	reqData := AIRequest{
		AgentType:  "router",
		PromptText: prompt,
	}
	jsonData, _ := json.Marshal(reqData)

	// 2. ยิง API ไปที่ FastAPI
	resp, err := http.Post(aiEngineEndpoint(), "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return models.RouterResponse{}, fmt.Errorf("failed to connect to AI Engine: %w", err)
	}
	defer resp.Body.Close()

	// 3. อ่านผลลัพธ์ที่ Python ตอบกลับมา
	body, _ := io.ReadAll(resp.Body)
	var aiResp AIResponse
	json.Unmarshal(body, &aiResp)

	// 4. แปลงคำตอบ JSON (String) กลับเป็น Struct ของ Go
	var response models.RouterResponse
	err = json.Unmarshal([]byte(aiResp.Response), &response)
	if err != nil {
		return models.RouterResponse{}, fmt.Errorf("failed to parse AI response: %w", err)
	}

	elapsed := time.Since(startTime)
	telemetry.RecordLatency("router", elapsed)
	telemetry.AddTokens(prompt, aiResp.Response)

	return response, nil
}
