package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const maxLogBytes = 4000 // ตัด error log ไม่ให้ยาวเกินจำเป็นตอนส่งเข้า AI (ประหยัด token)

// Run รันทั้ง pipeline ให้กับ image เดียวโดยใช้ DockerRunner จริง — นี่คือทางเข้าปกติที่ deploy_handler.go เรียก
func Run(ctx context.Context, image string, role string, userEnv map[string]string) (*Output, error) {
	return RunWith(ctx, image, role, userEnv, DockerRunner{})
}

// RunWith รันทั้ง pipeline โดยรับ Runner มาจากข้างนอก (DockerRunner ของจริง หรือ MockRunner จำลอง)
// เพื่อให้เทสต์/demo ได้โดยไม่ต้องมี Docker daemon เลย — logic การแปลง JSON ทั้งหมดใช้โค้ดชุดเดียวกัน
// ไม่ว่า runner จะเป็นตัวไหน (นี่คือส่วนที่พิสูจน์ว่า context map แปลงเป็น JSON ได้จริง)
func RunWith(ctx context.Context, image string, role string, userEnv map[string]string, runner Runner) (*Output, error) {
	if err := runner.Pull(ctx, image); err != nil {
		return nil, fmt.Errorf("pull: %w", err)
	}

	contextMap, err := inspect(ctx, image, runner)
	if err != nil {
		return nil, fmt.Errorf("inspect: %w", err)
	}

	envBreakdown := buildEnvBreakdown(contextMap.EnvFromImage, userEnv)
	runtime := runQuarantined(ctx, image, envBreakdown, runner)

	out := &Output{
		Components: []Component{
			{
				Role:       role,
				Image:      image,
				ContextMap: contextMap,
				Env:        envBreakdown,
				Runtime:    runtime,
			},
		},
		IntegrationCheck: IntegrationCheck{
			Attempted: false,
			Reason:    "only a single image was submitted — no counterpart (frontend/backend) available to test connectivity against",
		},
	}
	return out, nil
}

// dockerInspectOutput = โครงสร้างย่อยของ `docker inspect` ที่เราสนใจเท่านั้น (ตัด field ที่ไม่เกี่ยวออกทั้งหมด)
// struct นี้คือหัวใจของคำถาม "context map แปลงเป็น JSON ได้จริงไหม" — ต้อง parse raw bytes จาก runner.Inspect
// (ไม่ว่าจะมาจาก docker จริงหรือ MockRunner) ให้ตรงกับโครงสร้างนี้ได้เสมอ
type dockerInspectOutput struct {
	Config struct {
		ExposedPorts map[string]struct{} `json:"ExposedPorts"`
		Entrypoint   []string            `json:"Entrypoint"`
		Cmd          []string            `json:"Cmd"`
		WorkingDir   string              `json:"WorkingDir"`
		Env          []string            `json:"Env"`
	} `json:"Config"`
}

// inspect รับ raw JSON bytes จาก runner.Inspect แล้ว parse เป็น ContextMap — Docker คืน JSON มาอยู่แล้ว
// แค่เลือก field ที่ต้องใช้มาจัดใหม่ ไม่ต้อง parse โครงสร้างไฟล์เองเลย
func inspect(ctx context.Context, image string, runner Runner) (ContextMap, error) {
	stdout, err := runner.Inspect(ctx, image)
	if err != nil {
		return ContextMap{}, err
	}

	var raw []dockerInspectOutput
	if err := json.Unmarshal(stdout, &raw); err != nil {
		return ContextMap{}, fmt.Errorf("unexpected docker inspect output: %w", err)
	}
	if len(raw) == 0 {
		return ContextMap{}, errors.New("docker inspect returned no results")
	}

	cfg := raw[0].Config
	ports := make([]string, 0, len(cfg.ExposedPorts))
	for p := range cfg.ExposedPorts {
		ports = append(ports, p)
	}

	return ContextMap{
		ExposedPorts: ports,
		Entrypoint:   cfg.Entrypoint,
		Cmd:          cfg.Cmd,
		WorkingDir:   cfg.WorkingDir,
		EnvFromImage: redactSecrets(cfg.Env),
	}, nil
}

// buildEnvBreakdown แยก env ตามที่มา (from_image / user_provided) — sandbox_injected ปล่อยว่างไว้ก่อน
// เพราะ auto-provision sidecar (เช่น DB ปลอมให้ backend-only ทดสอบ) ยังไม่ได้ implement ในรอบนี้
func buildEnvBreakdown(fromImage []string, userEnv map[string]string) EnvBreakdown {
	userList := make([]string, 0, len(userEnv))
	for k, v := range userEnv {
		switch {
		case looksLikeSecret(k):
			userList = append(userList, k+"=<redacted>")
		case looksLikeSecretValue(v):
			userList = append(userList, k+"=<redacted:contains-credentials>")
		default:
			userList = append(userList, k+"="+v)
		}
	}
	return EnvBreakdown{
		FromImage:    fromImage,
		UserProvided: userList,
	}
}

// runQuarantined สั่ง runner รันจริง แล้วแปลง ContainerResult ดิบให้เป็น RuntimeResult ที่ตัด log ยาวเกินไปแล้ว
func runQuarantined(ctx context.Context, image string, env EnvBreakdown, runner Runner) RuntimeResult {
	var envArgs []string
	for _, kv := range env.UserProvided {
		if !strings.Contains(kv, "=<redacted") { // ค่าที่ redact ไปแล้ว (ไม่ว่าจะทางไหน) ไม่ใช่ค่าจริง ห้ามส่งเข้า container
			envArgs = append(envArgs, "-e", kv)
		}
	}

	cr, err := runner.RunContainer(ctx, image, envArgs)
	if err != nil {
		return RuntimeResult{Started: false, ErrorLog: err.Error()}
	}
	if cr.TimedOut {
		return RuntimeResult{Started: true, TimedOut: true, ErrorLog: "exceeded the time limit — no clear error, but did not exit normally either"}
	}

	errorLog := strings.TrimSpace(cr.Stderr)
	if len(errorLog) > maxLogBytes {
		errorLog = errorLog[:maxLogBytes] + "...(truncated)"
	}
	return RuntimeResult{Started: true, ExitCode: cr.ExitCode, ErrorLog: errorLog}
}

// redactSecrets กันค่า secret หลุดเข้า context ที่จะป้อนให้ LLM — เก็บแค่ชื่อ key ไว้ให้ AI รู้ว่ามี env ตัวนี้
// เช็ค 2 ทาง: (1) ชื่อ key หน้าตาเป็น secret (2) ค่าเป็น connection string ที่ฝัง credential ไว้ในตัวเอง
// (เช่น DATABASE_URL=postgres://user:pass@db:5432/app — ชื่อ key ไม่เข้าเงื่อนไขไหนเลย แต่ค่ามี password ฝังอยู่)
func redactSecrets(env []string) []string {
	out := make([]string, len(env))
	for i, e := range env {
		key, value, found := strings.Cut(e, "=")
		if !found {
			out[i] = e
			continue
		}
		switch {
		case looksLikeSecret(key):
			out[i] = key + "=<redacted>"
		case looksLikeSecretValue(value):
			out[i] = key + "=<redacted:contains-credentials>"
		default:
			out[i] = e
		}
	}
	return out
}

func looksLikeSecret(key string) bool {
	upper := strings.ToUpper(key)
	for _, suffix := range []string{"_KEY", "_SECRET", "_TOKEN", "_PASSWORD", "_PASS", "_CREDENTIAL"} {
		if strings.HasSuffix(upper, suffix) {
			return true
		}
	}
	return false
}

// looksLikeSecretValue จับรูปแบบ connection string ที่ฝัง user:password ไว้ใน URL เอง
// เช่น postgres://user:pass@host, mysql://root:hunter2@localhost, redis://:onlypassword@host
// (ไม่สนใจชื่อ key เลย เพราะ DATABASE_URL/REDIS_URL/MONGO_URI ฯลฯ ตั้งชื่อกันคนละแบบ เดาจากชื่อ key อย่างเดียวไม่พอ)
func looksLikeSecretValue(value string) bool {
	schemeIdx := strings.Index(value, "://")
	if schemeIdx == -1 {
		return false
	}
	rest := value[schemeIdx+3:]
	atIdx := strings.Index(rest, "@")
	if atIdx == -1 {
		return false
	}
	userinfo := rest[:atIdx]
	// ต้องมี ":" อยู่ในส่วน userinfo (user:pass@ หรือ :pass@) ถึงจะถือว่าเป็น credential จริง
	// ไม่งั้น URL ธรรมดาที่มีแค่ user@host (ไม่มี password) จะโดน flag ผิดๆ ไปด้วย
	return strings.Contains(userinfo, ":")
}
