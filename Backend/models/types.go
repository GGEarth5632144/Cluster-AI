// เป็นตัวกำหนดโครงสร้างข้อมูล (Struct) ทั้งหมด เพื่อให้ทุกส่วนคุยภาษาเดียวกัน (เช่น โครงสร้างของ IncomingAlert, ExpertResponse)
package models

import "custer-ai-sandbox"

// ---------------------------------------------------------
// ข้อมูลตั้งต้นที่ระบบได้รับ (จาก Log หรือ Monitoring)
// ---------------------------------------------------------
type IncomingAlert struct {
	RequestID string `json:"request_id"`
	ErrorLog  string `json:"error_log"`
	// ContextMap เป็น JSON string ที่โดน Trim มาแล้วเพื่อประหยัด Token
	TrimmedContextMap string `json:"trimmed_context_map"`
}

// ---------------------------------------------------------
// สมองส่วนที่ 1: The Router
// ---------------------------------------------------------
// สิ่งที่บังคับให้ Router ตอบกลับมา (Prefill JSON จะบังคับพ่นโครงสร้างนี้)
type RouterResponse struct {
	TargetAgent string `json:"target_agent"` // เช่น "database_expert", "go_backend_expert"
}

// ---------------------------------------------------------
// สมองส่วนที่ 2: The Experts
// ---------------------------------------------------------
type ExpertPayload struct {
	TargetAgent    string `json:"target_agent"`
	ErrorLog       string `json:"error_log"`
	ContextMap     string `json:"context_map"`
	PastExperience string `json:"past_experience"` // ดึงมาจาก Vector DB (หรือ Mock ไว้ก่อน)
}

// สิ่งที่คาดหวังให้ Expert ตอบกลับมา (มีการบังคับใช้ XML tags ใน Prompt)
type ExpertResponse struct {
	Scratchpad    string `json:"scratchpad"`    // การคิดวิเคราะห์ (Chain-of-Thought)
	ProposedFix   string `json:"proposed_fix"`  // โค้ดหรือคำสั่งที่เสนอ
	Justification string `json:"justification"` // เหตุผลทางเทคนิค
}

// ---------------------------------------------------------
// สมองส่วนที่ 3: The Evaluator & Red-Team
// ---------------------------------------------------------
type EvaluatorPayload struct {
	OriginalError string `json:"original_error"`
	ProposedFix   string `json:"proposed_fix"`
	DryRunResult  string `json:"dry_run_result"` // ผลลัพธ์จากการจำลองรันใน Sandbox
}

// สิ่งที่คาดหวังให้ Evaluator ตอบกลับมา
type EvaluatorResponse struct {
	Status          string `json:"status"`           // "approved" หรือ "rejected"
	FeedbackInsight string `json:"feedback_insight"` // ข้อเสนอแนะเชิงปฏิบัติการ หากถูก reject
}

// ---------------------------------------------------------
// HTTP Review Job — สัญญาระหว่าง Caesar-Cluster กับ Cluster-AI (POST/GET /api/review)
// ---------------------------------------------------------
// สถานะของ ReviewJob ตลอดวงจรชีวิต — Caesar-Cluster poll ดูค่านี้จนกว่าจะถึงสถานะ terminal
// (needs_confirmation / escalated / failed)
const (
	StatusQueued            = "queued"             // รับเข้าคิวแล้ว ยังไม่เริ่มทำงานจริง
	StatusReviewing         = "reviewing"          // sandbox/AI loop กำลังทำงานอยู่
	StatusNeedsConfirmation = "needs_confirmation" // sandbox ผ่านตั้งแต่แรก หรือ AI แก้จนผ่านแล้ว — รอ human confirm ฝั่ง Caesar-Cluster
	StatusEscalated         = "escalated"          // วนแก้ครบโควตารอบแล้วยังไม่ผ่าน (Circuit Breaker) ต้องให้คนมาดูเอง
	StatusFailed            = "failed"             // ระบบข้างในพังเอง (ต่อ AI Engine ไม่ได้ ฯลฯ) ไม่ใช่ error ของโค้ดที่ user ส่งมา
)

// ReviewSubmission = body ของ POST /api/review — คำขอจาก Caesar-Cluster ให้ตรวจ/แก้ก่อน deploy จริง
// ส่งมาทุกครั้งที่ user เรียก POST /api/services ฝั่ง Caesar-Cluster (ทุก service ใหม่ต้องผ่านด่านนี้เสมอ)
type ReviewSubmission struct {
	RequestID   string `json:"request_id"` // ID ของฝั่ง Caesar-Cluster (AIReviewRequest.ID) ใช้ correlate กลับ — ไม่ใช่ ID ที่ Cluster-AI สร้างเอง
	ServiceName string `json:"service_name"`
	Image       string `json:"image"`
	CPUMilli    int    `json:"cpu_milli"`
	RAMMB       int    `json:"ram_mb"`
	ComposeYAML string `json:"compose_yaml"` // ไม่บังคับ — ถ้ามีจะเอาไปสแกนสร้าง Context Map จริง (preflight.GenerateContextMapFromYAML)
	// ถ้าไม่มีจะประกอบ context map ขั้นต่ำจาก ServiceName/Image/CPUMilli/RAMMB แทน (ดู orchestrator/review.go: buildContextMap)
}

// ReviewResult = สิ่งที่ GET /api/review/{request_id} ตอบกลับ — สถานะปัจจุบันของ job นี้ ณ เวลาที่ถาม
type ReviewResult struct {
	RequestID       string `json:"request_id"`
	Status          string `json:"status"`
	AttemptCount    int    `json:"attempt_count"`
	TargetAgent     string `json:"target_agent,omitempty"`
	ProposedFix     string `json:"proposed_fix,omitempty"`
	Justification   string `json:"justification,omitempty"`
	FeedbackInsight string `json:"feedback_insight,omitempty"`
	ErrorMessage    string `json:"error_message,omitempty"` // ใช้เฉพาะตอน status=failed
	UpdatedAt       string `json:"updated_at"`              // RFC3339
}

// ---------------------------------------------------------
// HTTP Deploy Job — ช่องทาง Caesar-Cluster frontend ส่ง docker_url + env_vars มา (POST/GET /api/deploy)
// ---------------------------------------------------------
const (
	StatusDeployReceived   = "received"   // รับข้อมูลแล้ว ยังไม่เริ่ม sandbox
	StatusDeployProcessing = "processing" // sandbox กำลังรันอยู่ (pull -> inspect -> quarantine run)
	StatusDeployDone       = "done"       // sandbox ทดสอบผ่าน (ไม่ได้แปลว่า deploy ขึ้น production จริงแล้ว — แค่ทดสอบผ่าน)
	StatusDeployFailed     = "failed"     // sandbox เจอ error ระหว่างทดสอบ หรือระบบพังเอง (แยกกันดูได้จาก Message/SandboxOutput)
)

// DeployRequest = body ของ POST /api/deploy — Caesar-Cluster frontend ส่ง docker URL + env มา
type DeployRequest struct {
	ServiceName string            `json:"service_name"`
	DockerURL   string            `json:"docker_url"`
	EnvVars     map[string]string `json:"env_vars"`
	// Role = "frontend" | "backend" | "unspecified" (ไม่ส่งมา = unspecified) — ใช้บอก sandbox ว่าควรทดสอบ
	// scope แค่ไหน (ดู AI_INTEGRATION.md เรื่อง partial deployment — เดายากกว่าให้ผู้ส่งประกาศมาตรงๆ)
	Role string `json:"role,omitempty"`
}

// DeployResult = response ของ POST /api/deploy และ GET /api/deploy/{job_id}
type DeployResult struct {
	JobID       string            `json:"job_id"`
	ServiceName string            `json:"service_name"`
	DockerURL   string            `json:"docker_url"`
	EnvVars     map[string]string `json:"env_vars"`
	Status      string            `json:"status"`
	Message     string            `json:"message"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
	// SandboxOutput = context map + error log + env breakdown เต็มรูปแบบจาก sandbox.Run — ว่าง (nil) จนกว่า
	// จะถึง status done/failed เก็บเป็น struct จริงแยกจาก Message (string) เพื่อไม่ต้องยัด JSON ซ้อนลงใน string เดียว
	SandboxOutput *sandbox.Output `json:"sandbox_output,omitempty"`
}
