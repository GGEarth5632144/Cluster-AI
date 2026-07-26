// เก็บสถานะของ ReviewJob แต่ละงานไว้ในหน่วยความจำล้วนๆ ไม่มี DB
// Caesar-Cluster เป็นคนเก็บประวัติถาวรของตัวเองอยู่แล้ว (ตาราง ai_review_requests) — ที่นี่แค่ต้องเก็บพอให้
// GET /api/review/{id} poll ทันช่วงที่ job ยังทำงานอยู่ หาย/รีสตาร์ตแล้วข้อมูลหายก็ไม่เป็นไร เพราะไม่ใช่ system of record
package store

import (
	"sync"
	"time"

	"custer-ai-backend/models"
)

// ReviewJob = สถานะของงานตรวจ/แก้ 1 งาน — ห่อ models.ReviewResult ด้วย mutex ของตัวเอง
// เพื่อให้หลาย goroutine (handler ที่รับ poll เข้ามา + orchestrator ที่กำลังรันอยู่เบื้องหลัง) แก้ไข/อ่านพร้อมกันได้ปลอดภัย
type ReviewJob struct {
	mu     sync.Mutex
	result models.ReviewResult
}

// Update แก้ไขข้อมูลของ job แบบปลอดภัยต่อ concurrency ผ่าน callback
// (กันลืมล็อกตอนต้องแก้หลาย field พร้อมกันในจุดเดียว เช่น Status + ProposedFix)
func (j *ReviewJob) Update(fn func(r *models.ReviewResult)) {
	j.mu.Lock()
	defer j.mu.Unlock()
	fn(&j.result)
	j.result.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

// Snapshot คืนสำเนาข้อมูลปัจจุบัน ปลอดภัยสำหรับ handler เอาไป encode เป็น JSON ตอบกลับ
func (j *ReviewJob) Snapshot() models.ReviewResult {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.result
}

// Store = ที่เก็บ ReviewJob ทั้งหมดที่กำลัง/เพิ่งทำงาน คีย์ด้วย RequestID (ของฝั่ง Caesar-Cluster)
type Store struct {
	mu   sync.RWMutex
	jobs map[string]*ReviewJob
}

// New สร้าง store เปล่า — ถูกเรียกครั้งเดียวตอน start server
func New() *Store {
	return &Store{jobs: make(map[string]*ReviewJob)}
}

// Create เริ่ม job ใหม่ด้วยสถานะ queued — ถ้ามี RequestID นี้อยู่แล้วจะทับของเดิม
// (เผื่อ Caesar-Cluster ยิงซ้ำหลัง timeout ของฝั่งมันเอง ให้เริ่มนับใหม่ได้โดยไม่ค้าง)
func (s *Store) Create(requestID string) *ReviewJob {
	job := &ReviewJob{
		result: models.ReviewResult{
			RequestID: requestID,
			Status:    models.StatusQueued,
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		},
	}
	s.mu.Lock()
	s.jobs[requestID] = job
	s.mu.Unlock()
	return job
}

// Get คืน job ที่มีอยู่ตาม RequestID — ok=false ถ้าไม่เคย Create มาก่อน (หรือรอบก่อนหน้าโดนทับ/เซิร์ฟเวอร์เพิ่ง restart)
func (s *Store) Get(requestID string) (*ReviewJob, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[requestID]
	return job, ok
}
