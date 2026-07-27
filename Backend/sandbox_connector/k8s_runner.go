// K8sSandboxRunner = ตัวรัน sandbox ของจริงที่จะคุยกับ Kubernetes API (ยังไม่ได้ implement)
// ถูกเลือกใช้เมื่อ SANDBOX_RUNNER=kubernetes ใน cmd/server/main.go
package sandbox_connector

import (
	"context"
	"fmt"
)

// K8sSandboxRunner จะสร้าง K8s namespace ชั่วคราวแบบจำกัดสิทธิ์ทุกครั้งที่ทดสอบ 1 คำขอ แล้วลบทิ้งทันทีหลังจบ
// ตอนลงมือทำจริง ให้ใช้ k8s.io/client-go เหมือนที่ Caesar-Cluster วางแผนไว้กับ KubernetesProvisioner
// (ถ้า kubeConfig ว่าง = รันอยู่ใน cluster เอง ให้ใช้ rest.InClusterConfig())
//
// โครงที่ต้องทำต่อ (ตาม "Quarantine Execution" ในเอกสารสถาปัตยกรรมเฟส 1):
//  1. สร้าง Namespace ชั่วคราว (ตั้งชื่อแบบ sandbox-<request_id> กันชนกับ namespace จริงของ Caesar-Cluster)
//     พร้อม ResourceQuota ตาม cpuMilli/ramMB ที่ขอ
//  2. NetworkPolicy แบบ default-deny + ปิด egress ทั้งหมด (กันโหลดข้อมูลแปลกปลอมออกนอก cluster ระหว่างทดสอบ)
//  3. Deploy image เข้าไปแล้ว poll pod status/log สักพัก (เช่น รอจนกว่าจะ Ready หรือ CrashLoopBackOff หรือ timeout)
//  4. ดึง log ล่าสุดออกมาเป็น errorLog แล้วลบ namespace ทิ้งทันทีไม่ว่าผลจะเป็นยังไง (กันเปลืองทรัพยากร cluster)
//
// สำคัญ: namespace ทดสอบนี้ต้องแยกขาดจาก namespace งานจริงของ Caesar-Cluster เสมอ ไม่ใช้ตัวเดียวกัน
// เพื่อไม่ให้การทดสอบ (ที่อาจพังได้ตามธรรมชาติ) ไปกระทบโควตา/บริการจริงของ user
type K8sSandboxRunner struct {
	kubeConfig string // path ของ kubeconfig; ว่าง = in-cluster
}

// NewK8sSandboxRunner ประกอบ runner — ถูกเรียกจาก cmd/server/main.go เมื่อ SANDBOX_RUNNER=kubernetes
func NewK8sSandboxRunner(kubeConfig string) *K8sSandboxRunner {
	return &K8sSandboxRunner{kubeConfig: kubeConfig}
}

func (k *K8sSandboxRunner) RunAndCapture(ctx context.Context, image string, cpuMilli, ramMB int) (string, error) {
	return "", fmt.Errorf("k8s sandbox runner: ยังไม่ได้ implement (RunAndCapture)")
}

func (k *K8sSandboxRunner) SimulateDryRun(ctx context.Context, proposedFix string) (string, error) {
	return "", fmt.Errorf("k8s sandbox runner: ยังไม่ได้ implement (SimulateDryRun)")
}
