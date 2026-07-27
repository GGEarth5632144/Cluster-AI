module custer-ai-backend

go 1.24.4

require (
	custer-ai-sandbox v0.0.0
	gopkg.in/yaml.v3 v3.0.1
)

// custer-ai-sandbox อยู่ในโฟลเดอร์ Sandbox/ ที่ระดับบนสุดของ repo (คนละ go.mod ของตัวเอง) — ไม่ใช่ published module
// จริงบน internet เลยต้อง replace ชี้ไปที่ path จริงเสมอ (เหมือน Backend/AI ที่แยกกันเป็นคนละ service)
replace custer-ai-sandbox => ../Sandbox
