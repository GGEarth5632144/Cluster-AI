// นี่คือหัวใจสำคัญของลูป ทำหน้าที่เรียกใช้ sandbox_connector เพื่อดึงข้อมูล จากนั้นส่งให้ router -> expert -> evaluator ทำงาน
// (flow นี้ใช้กับ cmd/demo เท่านั้น — flow จริงที่ Caesar-Cluster เรียกผ่าน HTTP อยู่ที่ orchestrator/review.go)
package orchestrator

import (
	"context"
	"fmt"

	"custer-ai-backend/agents"
	"custer-ai-backend/memory"
	"custer-ai-backend/preflight"
	"custer-ai-backend/sandbox_connector"
	"custer-ai-backend/telemetry"
)

// RunWorkflow จัดการสายพานการทำงานทั้งหมด พร้อมระบบ Circuit Breaker
func RunWorkflow(mockFilePath string) error {
	fmt.Println("--- Starting Orchestrator Workflow ---")
	ctx := context.Background()
	runner := sandbox_connector.NewMockSandboxRunner()

	// 1. 🔍 ทำ Pre-Flight สแกนไฟล์ตั้งค่าระบบจริงเพื่อสร้าง Context Map อัตโนมัติ
	composeFilePath := "../Sandbox/docker-compose.yml"
	dynamicContextMap, err := preflight.GenerateContextMap(composeFilePath)
	if err != nil {
		fmt.Printf("[Warning] ไม่สามารถสแกนไฟล์ตั้งค่าได้ ใช้ค่าเริ่มต้นแทน: %v\n", err)
		dynamicContextMap = "{\"note\": \"fallback context map\"}"
	}

	// 2. โหลดข้อมูล Error Alert ผ่าน Sandbox Connector
	alert, err := sandbox_connector.LoadMockAlert(mockFilePath)
	if err != nil {
		return fmt.Errorf("workflow failed to load alert: %w", err)
	}

	// 3. ผสาน Context Map ที่สแกนมาสดๆ เข้าไปใน Alert แทนที่ของเดิม
	alert.TrimmedContextMap = dynamicContextMap

	fmt.Printf("[System] Loaded Request ID: %s (พร้อม Context Map จาก Docker Compose อัตโนมัติ)\n", alert.RequestID)

	// 4. สมองส่วนที่ 1: Triage Router คัดแยกประเภท Error
	routerResult, err := agents.RunRouter(alert)
	if err != nil {
		return fmt.Errorf("router failed: %w", err)
	}
	fmt.Printf("[Orchestrator] Triage completed. Target Agent: %s\n", routerResult.TargetAgent)

	// 5. กำหนดค่าสำหรับ Circuit Breaker Loop
	maxRetries := 3
	retryCount := 0
	currentErrorLog := alert.ErrorLog

	for retryCount < maxRetries {
		telemetry.UpdateCircuitState(retryCount+1, "triggered")
		fmt.Printf("\n--- Attempt Cycle: %d / %d ---\n", retryCount+1, maxRetries)

		// สมองส่วนที่ 2: Experts แก้ไขปัญหา
		expertResult, err := agents.RunExpert(routerResult.TargetAgent, alert)
		if err != nil {
			return fmt.Errorf("expert failed: %w", err)
		}
		fmt.Printf("[Orchestrator] Expert proposed fix:\n%s\n", expertResult.ProposedFix)

		// จำลองการทำ Dry-Run ผ่าน Sandbox Connector
		dryRunResult, err := runner.SimulateDryRun(ctx, expertResult.ProposedFix)
		if err != nil {
			return fmt.Errorf("dry-run failed: %w", err)
		}
		fmt.Printf("[Orchestrator] Dry-Run Result: %s\n", dryRunResult)

		// สมองส่วนที่ 3: Evaluator & Red-Team ตรวจสอบความปลอดภัย
		evaluatorResult, err := agents.RunEvaluator(expertResult.ProposedFix, currentErrorLog, alert.TrimmedContextMap, dryRunResult)
		if err != nil {
			return fmt.Errorf("evaluator failed: %w", err)
		}

		fmt.Printf("[Orchestrator] Evaluator Status: %s\n", evaluatorResult.Status)

		// หากผ่านการตรวจสอบ (Approved) ถือว่าจบกระบวนการสำเร็จ
		if evaluatorResult.Status == "approved" {
			fmt.Println("[Orchestrator] Code approved successfully!")
			fmt.Printf("[Orchestrator] Final Insight: %s\n", evaluatorResult.FeedbackInsight)

			err := memory.SaveSuccessfulCase(currentErrorLog, expertResult.ProposedFix, evaluatorResult.FeedbackInsight)
			if err != nil {
				fmt.Printf("[Warning] Failed to save memory: %v\n", err)
			} else {
				fmt.Println("[System] บันทึกความจำลง Post-Mortem Database เรียบร้อยแล้ว (ระบบฉลาดขึ้น!)")
			}
			telemetry.UpdateCircuitState(retryCount+1, "approved")
			return nil
		}

		// หากไม่ผ่าน (Rejected) เตรียมวนลูปแก้ใหม่
		fmt.Printf("[Orchestrator] Code rejected. Feedback: %s\n", evaluatorResult.FeedbackInsight)
		retryCount++

		// อัปเดต Error Log เพื่อแนบ Feedback กลับไปให้ Expert ในรอบถัดไป
		currentErrorLog = fmt.Sprintf("Previous fix rejected. Feedback: %s", evaluatorResult.FeedbackInsight)
	}

	// ถึงตรงนี้ได้แค่ทางเดียวคือ retryCount == maxRetries (วนจนครบโควตาแล้วยังไม่ approved)
	// เดิมเช็ค retryCount > 3 ซึ่งเป็นไปไม่ได้เลยเพราะ loop ออกตอน retryCount == maxRetries พอดี
	// ทำให้สถานะ "halted" ไม่เคยถูกบันทึกจริง — แก้ให้บันทึกทุกครั้งที่มาถึงจุดนี้
	telemetry.UpdateCircuitState(maxRetries, "halted")
	// 6. ตัดการทำงานด้วย Circuit Breaker เมื่อเกินจำนวนรอบที่กำหนด
	return fmt.Errorf("[Circuit Breaker] Max retry limit (%d) reached. Workflow halted. Escalating to Human.", maxRetries)
}
