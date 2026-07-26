// เป็นตัวกำหนดโครงสร้างข้อมูล (Struct) ทั้งหมด เพื่อให้ทุกส่วนคุยภาษาเดียวกัน (เช่น โครงสร้างของ IncomingAlert, ExpertResponse)
package models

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
	Scratchpad    string `json:"scratchpad"`     // การคิดวิเคราะห์ (Chain-of-Thought)
	ProposedFix   string `json:"proposed_fix"`   // โค้ดหรือคำสั่งที่เสนอ
	Justification string `json:"justification"`  // เหตุผลทางเทคนิค
}

// ---------------------------------------------------------
// สมองส่วนที่ 3: The Evaluator & Red-Team
// ---------------------------------------------------------
type EvaluatorPayload struct {
	OriginalError  string `json:"original_error"`
	ProposedFix    string `json:"proposed_fix"`
	DryRunResult   string `json:"dry_run_result"` // ผลลัพธ์จากการจำลองรันใน Sandbox
}

// สิ่งที่คาดหวังให้ Evaluator ตอบกลับมา
type EvaluatorResponse struct {
	Status          string `json:"status"`           // "approved" หรือ "rejected"
	FeedbackInsight string `json:"feedback_insight"` // ข้อเสนอแนะเชิงปฏิบัติการ หากถูก reject
}