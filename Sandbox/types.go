// Package sandbox ทำหน้าที่ pull image ผู้ใช้มาทดสอบใน environment จำกัดสิทธิ์ (quarantine) แล้วสรุปผลเป็น JSON
// เดียวก้อนเดียวส่งกลับไปให้ deploy_handler.go เก็บใน DeployResult
//
// Flow ที่ไฟล์นี้ implement ตรงตามที่ออกแบบไว้:
//  1. Pull            — ดึง image ลงมา
//  2. Static inspect  — docker inspect (ยังไม่รัน) ได้ context map เป็น JSON อยู่แล้วโดยไม่ต้อง parse เอง
//  3. Quarantine run   — รันจริงแบบจำกัด CPU/RAM + ปิด egress ดักจับ error
//  4. Merge            — รวมทุกอย่างเป็น Output ก้อนเดียว พร้อม redact ค่า secret ก่อนส่งออก
package sandbox

// ContextMap = สิ่งที่ได้จาก docker inspect ก่อนรันอะไรเลย (ขั้น Pre-Flight)
type ContextMap struct {
	ExposedPorts []string `json:"exposed_ports"`
	Entrypoint   []string `json:"entrypoint,omitempty"`
	Cmd          []string `json:"cmd,omitempty"`
	WorkingDir   string   `json:"working_dir,omitempty"`
	// EnvFromImage = ค่า ENV ที่ bake มากับ image ตอน build (ผ่าน redactSecrets แล้วเสมอ ห้ามมีค่า secret จริงหลุดออกไปให้ AI เห็น)
	EnvFromImage []string `json:"env_from_image"`
}

// RuntimeResult = สิ่งที่เกิดขึ้นตอนรันจริงในขั้น Quarantine Execution
type RuntimeResult struct {
	Started  bool   `json:"started"`
	ExitCode int    `json:"exit_code"`
	TimedOut bool   `json:"timed_out"`
	ErrorLog string `json:"error_log,omitempty"`
}

// EnvBreakdown = env ที่ container ได้รับจริงตอนรัน แยกตามที่มา (3 tier ตามที่คุยกันไว้)
// precedence ตอนรันจริง: SandboxInjected > UserProvided > FromImage (ทับกันเป็นชั้นๆ)
type EnvBreakdown struct {
	FromImage          []string `json:"from_image"`
	UserProvided       []string `json:"user_provided"`
	SandboxInjected    []string `json:"sandbox_injected,omitempty"`
	MissingDummyFilled []string `json:"missing_dummy_filled,omitempty"`
}

// Component = ผลการทดสอบของ image เดียว (ตอนนี้ deploy_handler.go ส่งมาแค่ทีละ image จาก DeployRequest.DockerURL
// เผื่ออนาคตขยายเป็นหลาย component ต่อคำขอ เก็บเป็น slice ไว้ตั้งแต่ต้น จะได้ไม่ต้องรื้อ schema ทีหลัง)
type Component struct {
	Role       string        `json:"role"` // "frontend" | "backend" | "unspecified" — deploy_handler.go ยังไม่มี field นี้ใน DeployRequest ตอนนี้ ใส่ "unspecified" ไปก่อน
	Image      string        `json:"image"`
	ContextMap ContextMap    `json:"context_map"`
	Env        EnvBreakdown  `json:"env"`
	Runtime    RuntimeResult `json:"runtime"`
}

// IntegrationCheck บอก AI ตรงๆ ว่าเทสต์ข้ามระบบเกิดขึ้นจริงไหม กันไม่ให้ AI มโนว่า "ต่อกันไม่ได้ = บั๊ก"
// ทั้งที่จริงๆ แค่ยังไม่มีอีกฝั่งให้ต่อ (ตรงกับหลัก Honesty ในเอกสาร prompt: ห้ามเดาเมื่อ context ไม่พอ)
type IntegrationCheck struct {
	Attempted bool   `json:"attempted"`
	Reason    string `json:"reason"`
}

// Output = JSON ก้อนเดียวที่ Run() คืนกลับ — นี่คือสิ่งที่จะถูกเก็บลง DeployResult แล้วส่งต่อให้ AI อ่าน
type Output struct {
	Components       []Component      `json:"components"`
	IntegrationCheck IntegrationCheck `json:"integration_check"`
}
