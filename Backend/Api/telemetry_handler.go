// จัดการ API Endpoint สำหรับส่งออกข้อมูลสถิติ (Latency, Tokens, Circuit Breaker) ให้ Frontend นำไปแสดงผล
package api

import (
	"encoding/json"
	"net/http"
	"custer-ai-backend/telemetry"
)

func HandleGetTelemetry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// ดึงข้อมูลจริงจากตัวเก็บสถิติกลางที่เราบันทึกไว้ระหว่างรันระบบ
	telemetry.Global.MuLock() // (หรือดึงผ่าน Getter ที่ปลอดภัย)
	data := telemetry.Global

	json.NewEncoder(w).Encode(data)
}