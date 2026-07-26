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