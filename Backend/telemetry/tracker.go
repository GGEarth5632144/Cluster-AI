// ระบบเก็บสถิติประสิทธิภาพการทำงาน (Latency, Token Economics, Circuit Status) แบบเรียลไทม์
package telemetry

import (
	"sync"
	"time"
)

// MetricData เก็บสถิติทั้งหมดของระบบ
type MetricData struct {
	mu               sync.Mutex
	Latencies        map[string]int64 `json:"latencies_ms"`
	PromptTokens     int              `json:"prompt_tokens"`
	CompletionTokens int              `json:"completion_tokens"`
	RetryCount       int              `json:"retry_count"`
	MaxRetries       int              `json:"max_retries"`
	CircuitStatus    string           `json:"circuit_status"`
}

// GlobalTelemetry ตัวแปรกลางสำหรับบันทึกสถิติ
var Global = &MetricData{
	Latencies:     make(map[string]int64),
	MaxRetries:    3,
	CircuitStatus: "normal",
}

// MetricSnapshot คือสำเนาข้อมูลของ MetricData แบบไม่มี mutex — ใช้ตอนจะส่งออกไปนอกแพ็กเกจ
// (เช่น encode เป็น JSON ให้ HTTP handler) เพราะ copy struct ที่มี sync.Mutex อยู่ข้างในตรงๆ ไม่ปลอดภัย
type MetricSnapshot struct {
	Latencies        map[string]int64 `json:"latencies_ms"`
	PromptTokens     int              `json:"prompt_tokens"`
	CompletionTokens int              `json:"completion_tokens"`
	RetryCount       int              `json:"retry_count"`
	MaxRetries       int              `json:"max_retries"`
	CircuitStatus    string           `json:"circuit_status"`
}

// Snapshot ล็อกแล้วก๊อปปี้ค่าปัจจุบันออกมาเป็น MetricSnapshot — ปลอดภัยสำหรับให้ handler อื่น
// (เช่น Api/telemetry_handler.go) เรียกอ่านระหว่างที่ RunWorkflow อาจกำลังเขียนอยู่พร้อมกัน
func (m *MetricData) Snapshot() MetricSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	latenciesCopy := make(map[string]int64, len(m.Latencies))
	for k, v := range m.Latencies {
		latenciesCopy[k] = v
	}

	return MetricSnapshot{
		Latencies:        latenciesCopy,
		PromptTokens:     m.PromptTokens,
		CompletionTokens: m.CompletionTokens,
		RetryCount:       m.RetryCount,
		MaxRetries:       m.MaxRetries,
		CircuitStatus:    m.CircuitStatus,
	}
}

// RecordLatency บันทึกเวลาประมวลผลของแต่ละสมอง
func RecordLatency(agentName string, duration time.Duration) {
	Global.mu.Lock()
	defer Global.mu.Unlock()
	Global.Latencies[agentName] = duration.Milliseconds()
}

// AddTokens จำลองการสะสมจำนวน Token (คำนวณคร่าวๆ จากความยาวข้อความ Prompt/Response)
func AddTokens(promptText, responseText string) {
	Global.mu.Lock()
	defer Global.mu.Unlock()

	// ตัวอย่างการประมาณค่า: 1 คำ หรือ 4 ตัวอักษรต่อ 1 Token โดยประมาณ
	pTokens := len(promptText) / 4
	cTokens := len(responseText) / 4

	Global.PromptTokens += pTokens
	Global.CompletionTokens += cTokens
}

// UpdateCircuitState อัปเดตสถานะของ Circuit Breaker
func UpdateCircuitState(retry int, status string) {
	Global.mu.Lock()
	defer Global.mu.Unlock()
	Global.RetryCount = retry
	Global.CircuitStatus = status
}
