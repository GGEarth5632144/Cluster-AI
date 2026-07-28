// รันวงจร Pre-Flight -> Sandbox -> (Router -> Expert -> Evaluator)* ให้กับ 1 คำขอที่มาจาก HTTP (Caesar-Cluster)
// ต่างจาก workflow.go (RunWorkflow) ตรงที่งานนี้อัปเดตสถานะเข้า store.ReviewJob ระหว่างทางแทนที่จะ print แล้วจบ
// เพื่อให้ GET /api/review/{id} เห็นความคืบหน้าได้แบบ real-time โดยไม่ต้องรอ workflow จบก่อน
package orchestrator

import (
	"context"
	"fmt"

	"custer-ai-backend/agents"
	"custer-ai-backend/memory"
	"custer-ai-backend/models"
	"custer-ai-backend/preflight"
	"custer-ai-backend/sandbox_connector"
	"custer-ai-backend/store"
	"custer-ai-backend/telemetry"
)

// maxReviewRetries = จำนวนรอบสูงสุดที่ยอมให้ Expert วนแก้กับ Evaluator ก่อนตัดจบด้วย Circuit Breaker
// (ค่าเดียวกับที่ RunWorkflow ใช้ — 3 รอบ ดู README: Circuit Breaker)
const maxReviewRetries = 3

// RunReviewJob รันทั้ง pipeline ให้กับคำขอ 1 อันจาก Caesar-Cluster โดยอัปเดตสถานะเข้า job ที่ store เก็บไว้ตลอดทาง
//
// ถูกเรียกเป็น goroutine แยกจาก HTTP handler เสมอ (ดู Api/review_handler.go: HandleSubmit) — handler ตอบ 202
// กลับไปทันทีไม่รอ งานนี้จึงต้องรับ ctx ของตัวเอง (context.Background()) ไม่ใช่ ctx ของ request ที่จะถูก cancel
// ทันทีที่ตอบ response กลับไปแล้ว
func RunReviewJob(ctx context.Context, job *store.ReviewJob, sub models.ReviewSubmission, runner sandbox_connector.SandboxRunner) {
	job.Update(func(r *models.ReviewResult) { r.Status = models.StatusReviewing })

	// 1. Pre-Flight — สร้าง Context Map จาก compose YAML ที่ส่งมา (ถ้ามี) หรือค่าขั้นต่ำจาก image/cpu/ram
	contextMap, err := buildContextMap(sub)
	if err != nil {
		fmt.Printf("[Warning] สร้าง Context Map ไม่สำเร็จ ใช้ค่าเริ่มต้นแทน: %v\n", err)
		contextMap = fmt.Sprintf(`{"note":"fallback context map","image":%q}`, sub.Image)
	}

	// 2. Quarantine Execution — ทดลองรันจริงใน sandbox (mock ตอนนี้ จนกว่าจะมี K8sSandboxRunner) ดูว่าพังไหม
	errorLog, err := runner.RunAndCapture(ctx, sub.Image, sub.CPUMilli, sub.RAMMB)
	if err != nil {
		job.Update(func(r *models.ReviewResult) {
			r.Status = models.StatusFailed
			r.ErrorMessage = fmt.Sprintf("sandbox runner error: %v", err)
		})
		return
	}

	// ไม่มี error เลย — ผ่านทันทีโดยไม่ต้องปลุก AI สักตัว (ตรงตามที่เอกสารสถาปัตยกรรมออกแบบไว้: AI ทั้ง 3 สมอง
	// ถูกปลุกก็ต่อเมื่อ "The Trigger" เกิดขึ้นจริงเท่านั้น — ประหยัดเวลา/token ในเคสส่วนใหญ่ที่ deploy ผ่านตั้งแต่แรก)
	if errorLog == "" {
		job.Update(func(r *models.ReviewResult) {
			r.Status = models.StatusNeedsConfirmation
			r.Justification = "Sandbox test passed on the first attempt, no errors found, no fix needed"
		})
		return
	}

	alert := models.IncomingAlert{
		RequestID:         sub.RequestID,
		ErrorLog:          errorLog,
		TrimmedContextMap: contextMap,
	}

	// 3. The Trigger — สมองส่วนที่ 1: Router คัดแยกว่าใครควรรับงานต่อ
	routerResult, err := agents.RunRouter(alert)
	if err != nil {
		job.Update(func(r *models.ReviewResult) {
			r.Status = models.StatusFailed
			r.ErrorMessage = fmt.Sprintf("router failed: %v", err)
		})
		return
	}
	job.Update(func(r *models.ReviewResult) { r.TargetAgent = routerResult.TargetAgent })

	// 4. Circuit Breaker Loop: Expert เสนอ fix -> Dry-Run -> Evaluator ตรวจ -> ผ่าน/วนใหม่
	currentErrorLog := errorLog
	for attempt := 1; attempt <= maxReviewRetries; attempt++ {
		job.Update(func(r *models.ReviewResult) { r.AttemptCount = attempt })
		telemetry.UpdateCircuitState(attempt, "triggered")

		expertResult, err := agents.RunExpert(routerResult.TargetAgent, alert)
		if err != nil {
			job.Update(func(r *models.ReviewResult) {
				r.Status = models.StatusFailed
				r.ErrorMessage = fmt.Sprintf("expert failed: %v", err)
			})
			return
		}
		job.Update(func(r *models.ReviewResult) {
			r.ProposedFix = expertResult.ProposedFix
			r.Justification = expertResult.Justification
		})

		dryRunResult, err := runner.SimulateDryRun(ctx, expertResult.ProposedFix)
		if err != nil {
			job.Update(func(r *models.ReviewResult) {
				r.Status = models.StatusFailed
				r.ErrorMessage = fmt.Sprintf("dry-run failed: %v", err)
			})
			return
		}

		evaluatorResult, err := agents.RunEvaluator(expertResult.ProposedFix, currentErrorLog, contextMap, dryRunResult)
		if err != nil {
			job.Update(func(r *models.ReviewResult) {
				r.Status = models.StatusFailed
				r.ErrorMessage = fmt.Sprintf("evaluator failed: %v", err)
			})
			return
		}

		if evaluatorResult.Status == "approved" {
			telemetry.UpdateCircuitState(attempt, "approved")
			if saveErr := memory.SaveSuccessfulCase(currentErrorLog, expertResult.ProposedFix, evaluatorResult.FeedbackInsight); saveErr != nil {
				fmt.Printf("[Warning] Failed to save memory: %v\n", saveErr)
			}
			job.Update(func(r *models.ReviewResult) {
				r.Status = models.StatusNeedsConfirmation
				r.FeedbackInsight = evaluatorResult.FeedbackInsight
			})
			return
		}

		// ถูก reject — เก็บ feedback ล่าสุดไว้ให้ poll เห็น แล้วแนบกลับไปให้ Expert ในรอบถัดไป
		job.Update(func(r *models.ReviewResult) { r.FeedbackInsight = evaluatorResult.FeedbackInsight })
		currentErrorLog = fmt.Sprintf("Previous fix rejected. Feedback: %s", evaluatorResult.FeedbackInsight)
	}

	// วนครบโควตารอบแล้วยังไม่ผ่าน — Circuit Breaker ตัดจบ ส่งต่อให้คนตัดสินใจเอง (Escalate to Human)
	telemetry.UpdateCircuitState(maxReviewRetries, "halted")
	job.Update(func(r *models.ReviewResult) { r.Status = models.StatusEscalated })
}

// buildContextMap สร้าง Context Map จาก compose YAML ที่ Caesar-Cluster ส่งมา (ถ้ามี)
// ถ้าไม่ได้แนบมา (user กรอกแค่ image/cpu/ram เอง ไม่ได้อ้างอิง compose ใดๆ) จะประกอบ context map ขั้นต่ำจากข้อมูลที่มีแทน
func buildContextMap(sub models.ReviewSubmission) (string, error) {
	if sub.ComposeYAML == "" {
		return fmt.Sprintf(
			`{"architecture_type":"single_service","service_name":%q,"image":%q,"cpu_milli":%d,"ram_mb":%d}`,
			sub.ServiceName, sub.Image, sub.CPUMilli, sub.RAMMB,
		), nil
	}
	return preflight.GenerateContextMapFromYAML(sub.ComposeYAML)
}
