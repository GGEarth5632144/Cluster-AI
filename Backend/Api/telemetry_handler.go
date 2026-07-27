// จัดการ API Endpoint สำหรับส่งออกข้อมูลสถิติ (Latency, Tokens, Circuit Breaker) ให้ Frontend นำไปแสดงผล
package api

import (
	"custer-ai-backend/telemetry"
	"encoding/json"
	"net/http"
)

func HandleGetTelemetry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// ดึงข้อมูลจริงจากตัวเก็บสถิติกลางที่เราบันทึกไว้ระหว่างรันระบบ ผ่าน Getter ที่ล็อก mutex ให้เอง
	data := telemetry.Global.Snapshot()

	json.NewEncoder(w).Encode(data)
}
