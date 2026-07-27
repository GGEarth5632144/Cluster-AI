package sandbox

import "context"

// Runner คือสัญญาที่ Run() ต้องการจากตัวที่ไปคุยกับ Docker จริง — จุดเดียวที่ผูกกับ docker CLI
// สลับเป็น DockerRunner (ของจริง) หรือ MockRunner (จำลอง ไม่แตะ docker เลย) ได้อิสระ โดย logic การแปลง
// JSON ใน Run() ใช้โค้ดชุดเดียวกันทั้งคู่ — นี่คือสิ่งที่พิสูจน์ว่า "แปลง context map เป็น JSON ได้จริง"
// เพราะเส้นทางการ parse เหมือนกันเป๊ะไม่ว่าข้อมูลดิบจะมาจาก docker จริงหรือ fixture ที่จำลองมา
type Runner interface {
	// Pull ดึง image ลงมา (ของจริง) หรือแค่ตรวจว่ารู้จัก image นี้ไหม (mock)
	Pull(ctx context.Context, image string) error

	// Inspect คืน raw JSON bytes แบบเดียวกับที่ `docker inspect <image>` คืนมาเป๊ะ (เป็น array ของ object เดียว)
	// Run() จะเอา bytes นี้ไป json.Unmarshal ต่อด้วยโค้ดชุดเดียวกันเสมอ ไม่ว่าจะมาจากไหน
	Inspect(ctx context.Context, image string) ([]byte, error)

	// RunContainer รัน container จริงแบบจำกัดสิทธิ์ (ของจริง) หรือคืนผลจำลอง (mock)
	RunContainer(ctx context.Context, image string, envArgs []string) (ContainerResult, error)
}

// ContainerResult = ผลดิบจากการรันจริง 1 ครั้ง ก่อนถูกแปลงเป็น RuntimeResult ใน Run()
type ContainerResult struct {
	ExitCode int
	TimedOut bool
	Stderr   string
}
