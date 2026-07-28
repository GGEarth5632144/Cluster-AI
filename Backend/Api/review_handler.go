// จัดการ API Endpoint สำหรับ Caesar-Cluster ยิงเข้ามาขอให้ตรวจ/แก้ service ใหม่ก่อน deploy จริง (async: submit + poll)
package api

import (
	"context"
	"encoding/json"
	"net/http"

	"custer-ai-backend/models"
	"custer-ai-backend/orchestrator"
	"custer-ai-backend/sandbox_connector"
	"custer-ai-backend/store"
)

// ReviewAPI รวม dependency ที่ handler ต้องใช้ (store เก็บ job ทั้งหมด + sandbox runner ที่เลือกไว้ตอน start server
// — mock ตอนนี้ สลับเป็น K8sSandboxRunner ทีหลังได้โดยไม่ต้องแก้ handler เลย)
type ReviewAPI struct {
	Store  *store.Store
	Runner sandbox_connector.SandboxRunner
}

// NewReviewAPI ประกอบ handler — ถูกเรียกจาก server.New ตอน start
func NewReviewAPI(s *store.Store, runner sandbox_connector.SandboxRunner) *ReviewAPI {
	return &ReviewAPI{Store: s, Runner: runner}
}

// HandleSubmit = POST /api/review — Caesar-Cluster ยิงเข้ามาทุกครั้งที่ user เรียก POST /api/services
//
// data flow: bind ReviewSubmission -> สร้าง job สถานะ queued ใน store -> เปิด goroutine แยกไปรัน
// orchestrator.RunReviewJob เบื้องหลัง -> ตอบ 202 พร้อมสถานะปัจจุบันทันที (ไม่รอ pipeline จบ)
func (h *ReviewAPI) HandleSubmit(w http.ResponseWriter, r *http.Request) {
	var sub models.ReviewSubmission
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if sub.RequestID == "" || sub.Image == "" {
		writeError(w, http.StatusBadRequest, "request_id and image are required")
		return
	}

	job := h.Store.Create(sub.RequestID)

	// รันเบื้องหลังด้วย context ของตัวเอง ไม่ผูกกับ request context ที่จะถูก cancel ทันทีที่ตอบ response กลับไปแล้ว
	go orchestrator.RunReviewJob(context.Background(), job, sub, h.Runner)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(job.Snapshot())
}

// HandleGet = GET /api/review/{request_id} — Caesar-Cluster poll ตรงนี้เป็นระยะจนกว่าสถานะจะ terminal
// (needs_confirmation / escalated / failed)
func (h *ReviewAPI) HandleGet(w http.ResponseWriter, r *http.Request) {
	requestID := r.PathValue("request_id")
	job, ok := h.Store.Get(requestID)
	if !ok {
		writeError(w, http.StatusNotFound, "review not found (may not have been submitted yet, or the server just restarted)")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job.Snapshot())
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
