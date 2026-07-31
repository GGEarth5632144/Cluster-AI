// ระบบความจำระยะยาว (Episodic Memory / RAG) สำหรับค้นหาเคสเก่าและบันทึกบทเรียนเมื่อแก้ปัญหาสำเร็จ
package memory

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// โครงสร้างของความจำ 1 เหตุการณ์
type PastCase struct {
	CaseID        string `json:"case_id"`
	ErrorSnippet  string `json:"error_snippet"`
	ResolvedFix   string `json:"resolved_fix"`
	LessonLearned string `json:"lesson_learned"`
}

// ragDBPath คืน path ของ post_mortem_db.json
// ตั้งค่าผ่าน RAG_DB_PATH env var — จำเป็นเมื่อรันบน AGX Orin หรือจาก directory อื่น
// ถ้าไม่ตั้งจะ fallback เป็น ../Sandbox/post_mortem_db.json (ใช้ได้เมื่อ cd Backend/ ก่อนรัน)
func ragDBPath() string {
	if p := os.Getenv("RAG_DB_PATH"); p != "" {
		return p
	}
	return "../Sandbox/post_mortem_db.json"
}

// RetrievePastExperience จำลองการค้นหาแบบ Vector Search ดึงเคสที่ใกล้เคียงที่สุด
func RetrievePastExperience(currentError string) string {
	fileData, err := os.ReadFile(ragDBPath())
	if err != nil {
		return "<past_experience>\n- No past experience found.\n</past_experience>"
	}

	var cases []PastCase
	if err := json.Unmarshal(fileData, &cases); err != nil {
		return "<past_experience>\n- Error loading past experience.\n</past_experience>"
	}

	// จำลองการค้นหา: ถ้าใน Error ปัจจุบัน มีคำตรงกับในอดีต ให้ดึงความจำนั้นมา
	var experiences []string
	for _, c := range cases {
		// ในระบบจริงตรงนี้จะใช้ Embedding Vector Search (เช่น Cosine Similarity)
		if strings.Contains(strings.ToLower(currentError), "nil") || strings.Contains(strings.ToLower(currentError), "pointer") {
			exp := fmt.Sprintf("- Case ID %s:\n  Problem: %s\n  Solution: %s\n  Lesson: %s",
				c.CaseID, c.ErrorSnippet, c.ResolvedFix, c.LessonLearned)
			experiences = append(experiences, exp)
		}
	}

	if len(experiences) == 0 {
		return "<past_experience>\n- No related past experience found for this specific error.\n</past_experience>"
	}

	return fmt.Sprintf("<past_experience>\n%s\n</past_experience>", strings.Join(experiences, "\n\n"))
}

// SaveSuccessfulCase บันทึกเคสที่แก้ปัญหาสำเร็จลงฐานข้อมูล
func SaveSuccessfulCase(errorLog string, approvedFix string, insight string) error {
	fileData, err := os.ReadFile(ragDBPath())
	var cases []PastCase
	if err == nil {
		json.Unmarshal(fileData, &cases)
	}

	// สร้าง Case ใหม่
	newCase := PastCase{
		CaseID:        fmt.Sprintf("CASE-%03d", len(cases)+1),
		ErrorSnippet:  errorLog, // ในระบบจริงจะถูกจับย่อ (Summarized) ก่อน
		ResolvedFix:   approvedFix,
		LessonLearned: insight,
	}

	cases = append(cases, newCase)

	// บันทึกกลับลงไฟล์
	newData, _ := json.MarshalIndent(cases, "", "  ")
	return os.WriteFile(ragDBPath(), newData, 0644)
}
