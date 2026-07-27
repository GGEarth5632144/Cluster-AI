// SandboxRunner คือสัญญาว่า "ตัวทดลองรันจริงใน sandbox" ต้องทำอะไรได้บ้าง
// เป็นจุดเดียวที่ผูกกับ K8s/container runtime จริง — orchestrator ที่เหลือไม่รู้จักรายละเอียดข้างในเลย
// (เดินตามแพทเทิร์นเดียวกับ services.Provisioner ฝั่ง Caesar-Cluster เป๊ะ — สลับ mock/ของจริงได้โดยไม่แก้ business logic)
package sandbox_connector

import "context"

type SandboxRunner interface {
	// RunAndCapture ทดลองรัน image ในสภาพแวดล้อมจำกัดสิทธิ์ (namespace แยก, ปิด egress, จำกัด CPU/RAM ตาม cpuMilli/ramMB)
	// คืน error log ที่เจอ (สตริงว่าง = รันผ่านไม่มีปัญหา เดินหน้าไปหน้า needs_confirmation ได้เลยไม่ต้องปลุก AI)
	// คืน Go error เฉพาะตอนตัว runner เองพังเอง (เช่น ต่อ cluster ไม่ได้) ไม่ใช่ตอน container ที่ทดสอบพัง
	RunAndCapture(ctx context.Context, image string, cpuMilli, ramMB int) (errorLog string, err error)

	// SimulateDryRun ทดสอบว่า ProposedFix ที่ Expert เสนอมาใหม่ยังใช้งานได้ไหม ก่อนส่งให้ Evaluator ตรวจต่อ
	SimulateDryRun(ctx context.Context, proposedFix string) (dryRunResult string, err error)
}
