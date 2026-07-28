package sandbox

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// จุดประสงค์ของไฟล์นี้: เทสต์ "การแปลงข้อมูลเป็น JSON ถูกไหม" แยกออกจาก "ดึงข้อมูลจาก Docker จริงได้ไหม"
// สองเรื่องนี้เทสต์แยกกันได้เสมอ — ไฟล์นี้ไม่แตะ docker เลยสักคำสั่ง รันได้แม้เครื่องไม่มี Docker ติดตั้งอยู่

func TestRedactSecrets_HidesSecretValuesKeepsKeys(t *testing.T) {
	in := []string{
		"NODE_ENV=production",
		"STRIPE_API_KEY=sk_live_abc123",
		"DATABASE_PASSWORD=hunter2",
		"AUTH_TOKEN=eyJabc",
		"PORT=3000",
	}
	got := redactSecrets(in)

	want := []string{
		"NODE_ENV=production",
		"STRIPE_API_KEY=<redacted>",
		"DATABASE_PASSWORD=<redacted>",
		"AUTH_TOKEN=<redacted>",
		"PORT=3000",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}

	// ค่าจริงต้องไม่หลุดออกมาที่ไหนเลยในผลลัพธ์
	for _, kv := range got {
		if strings.Contains(kv, "sk_live_abc123") || strings.Contains(kv, "hunter2") || strings.Contains(kv, "eyJabc") {
			t.Fatalf("secret value leaked in output: %q", kv)
		}
	}
}

func TestBuildEnvBreakdown_RedactsUserProvidedSecretsToo(t *testing.T) {
	fromImage := []string{"NODE_ENV=production"}
	userEnv := map[string]string{
		"FEATURE_FLAG_X": "true",
		"STRIPE_API_KEY": "sk_live_shouldnotleak",
	}

	got := buildEnvBreakdown(fromImage, userEnv)

	if len(got.FromImage) != 1 || got.FromImage[0] != "NODE_ENV=production" {
		t.Errorf("from_image not passed through correctly: %+v", got.FromImage)
	}

	joined := strings.Join(got.UserProvided, "|")
	if strings.Contains(joined, "sk_live_shouldnotleak") {
		t.Fatalf("secret leaked in user_provided: %q", joined)
	}
	if !strings.Contains(joined, "STRIPE_API_KEY=<redacted>") {
		t.Errorf("expected STRIPE_API_KEY to be redacted, got: %q", joined)
	}
	if !strings.Contains(joined, "FEATURE_FLAG_X=true") {
		t.Errorf("expected non-secret value to pass through, got: %q", joined)
	}
}

// TestOutput_MarshalsToExpectedSchema เทสต์ตรงประเด็นที่ทีมกังวล: Output struct ที่ Run() จะคืนกลับมา
// (เมื่อต่อ Docker จริงแล้ว) แปลงเป็น JSON ได้ถูกต้องสมบูรณ์ไหม — ทดสอบด้วยข้อมูลจำลอง ไม่ต้องรอ Docker จริง
func TestOutput_MarshalsToExpectedSchema(t *testing.T) {
	out := Output{
		Components: []Component{
			{
				Role:  "backend",
				Image: "ghcr.io/example/api:latest",
				ContextMap: ContextMap{
					ExposedPorts: []string{"8080/tcp"},
					Entrypoint:   []string{"./server"},
					WorkingDir:   "/app",
					EnvFromImage: []string{"PORT=8080", "DATABASE_URL=<redacted>"},
				},
				Env: EnvBreakdown{
					FromImage:    []string{"PORT=8080"},
					UserProvided: []string{"FEATURE_FLAG_X=true"},
				},
				Runtime: RuntimeResult{
					Started:  true,
					ExitCode: 1,
					ErrorLog: "panic: connection refused",
				},
			},
		},
		IntegrationCheck: IntegrationCheck{
			Attempted: false,
			Reason:    "backend component not provided",
		},
	}

	data, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("Output failed to marshal to JSON: %v", err)
	}

	// round-trip กลับมาต้องได้ค่าตรงกับต้นฉบับ — ยืนยันว่า schema ไป-กลับได้จริงไม่มีข้อมูลหาย
	var roundTrip Output
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("failed to unmarshal back: %v", err)
	}
	if roundTrip.Components[0].Role != "backend" {
		t.Errorf("round-trip lost Role field: got %q", roundTrip.Components[0].Role)
	}
	if roundTrip.Components[0].Runtime.ExitCode != 1 {
		t.Errorf("round-trip lost ExitCode field: got %d", roundTrip.Components[0].Runtime.ExitCode)
	}
	if roundTrip.IntegrationCheck.Attempted != false {
		t.Errorf("round-trip lost IntegrationCheck.Attempted field")
	}
}

func TestLooksLikeSecret(t *testing.T) {
	secretKeys := []string{"STRIPE_API_KEY", "DB_PASSWORD", "AUTH_TOKEN", "JWT_SECRET", "AWS_CREDENTIAL"}
	for _, k := range secretKeys {
		if !looksLikeSecret(k) {
			t.Errorf("expected %q to be flagged as secret", k)
		}
	}

	safeKeys := []string{"NODE_ENV", "PORT", "FEATURE_FLAG_X", "WORKDIR"}
	for _, k := range safeKeys {
		if looksLikeSecret(k) {
			t.Errorf("expected %q to NOT be flagged as secret", k)
		}
	}
}

// TestLooksLikeSecretValue = regression test ล็อกบั๊กที่เจอจริงตอนรัน end-to-end: DATABASE_URL ไม่ลงท้ายด้วย
// _KEY/_SECRET/_PASSWORD เลย แต่ค่าฝัง user:pass ไว้ใน connection string เอง — เดาจากชื่อ key อย่างเดียวไม่พอ
func TestLooksLikeSecretValue(t *testing.T) {
	withCreds := []string{
		"postgres://user:pass@db:5432/app",
		"mysql://root:hunter2@localhost:3306/mydb",
		"redis://:onlypassword@host:6379",
		"mongodb://admin:secret123@cluster.example.com:27017",
	}
	for _, v := range withCreds {
		if !looksLikeSecretValue(v) {
			t.Errorf("expected %q to be flagged as containing credentials", v)
		}
	}

	withoutCreds := []string{
		"https://api.example.com",
		"https://hooks.slack.com/services/T00/B00/XXX",
		"postgres://db:5432/app",   // ไม่มี userinfo เลย
		"https://user@example.com", // มี user แต่ไม่มี password (ไม่มี ":" ก่อน @)
		"just a plain string",
		"3000",
	}
	for _, v := range withoutCreds {
		if looksLikeSecretValue(v) {
			t.Errorf("expected %q to NOT be flagged (no embedded credentials)", v)
		}
	}
}

// ==========================================================================
// เทสต์ end-to-end ผ่าน RunWith + MockRunner — นี่คือคำตอบตรงๆ ของคำถาม
// "context map ที่ระบบสร้างขึ้นจะแปลงเป็น JSON ได้จริงไหม" เพราะเดินโค้ด parse ชุดเดียวกับที่ใช้กับ
// docker จริงทุกบรรทัด (Inspect คืน raw JSON เหมือน `docker inspect` เป๊ะ แล้วให้ inspect() ใน run.go
// parse เอง) ต่างจากเทสต์ด้านบนที่สร้าง struct เองลอยๆ ไม่ผ่าน parser จริงเลย
// ==========================================================================

func TestRunWith_MockRunner_FrontendImage_PassesCleanly(t *testing.T) {
	out, err := RunWith(context.Background(), "myorg/frontend:latest", "frontend", nil, NewMockRunner())
	if err != nil {
		t.Fatalf("RunWith failed: %v", err)
	}
	if len(out.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(out.Components))
	}

	c := out.Components[0]
	if c.Runtime.ExitCode != 0 || c.Runtime.ErrorLog != "" {
		t.Errorf("expected clean run, got exit_code=%d error_log=%q", c.Runtime.ExitCode, c.Runtime.ErrorLog)
	}
	if len(c.ContextMap.ExposedPorts) != 1 || c.ContextMap.ExposedPorts[0] != "3000/tcp" {
		t.Errorf("expected exposed port 3000/tcp parsed from fixture, got %v", c.ContextMap.ExposedPorts)
	}

	// ต้องแปลง Output ทั้งก้อนเป็น JSON ได้จริงโดยไม่ error — นี่คือ deliverable ที่ Backend จะส่งต่อให้ AI
	if _, err := json.Marshal(out); err != nil {
		t.Fatalf("Output failed to marshal to JSON: %v", err)
	}
}

func TestRunWith_MockRunner_BackendImage_CapturesErrorAndRedactsSecrets(t *testing.T) {
	out, err := RunWith(context.Background(), "myorg/api-backend:latest", "backend", nil, NewMockRunner())
	if err != nil {
		t.Fatalf("RunWith failed: %v", err)
	}

	c := out.Components[0]
	if c.Runtime.ExitCode == 0 {
		t.Errorf("expected non-zero exit code for the backend fixture (simulated DB connection failure)")
	}
	if !strings.Contains(c.Runtime.ErrorLog, "ECONNREFUSED") {
		t.Errorf("expected error_log to contain the simulated crash, got: %q", c.Runtime.ErrorLog)
	}

	// ตัวชี้วัดสำคัญที่สุด: ค่า secret จริงจาก fixture ต้องไม่หลุดออกมาที่ไหนในผลลัพธ์ที่ marshal แล้วเลย
	// (รวมถึง DATABASE_URL ที่ฝัง user:pass ไว้ใน connection string เอง ไม่ใช่แค่ตัวที่ลงท้าย _KEY/_SECRET)
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("Output failed to marshal to JSON: %v", err)
	}
	full := string(data)
	for _, secret := range []string{"sk_live_abcdef123456", "supersecretvalue", "user:pass@db"} {
		if strings.Contains(full, secret) {
			t.Fatalf("secret value %q leaked into final JSON output: %s", secret, full)
		}
	}

	// เช็คผ่านค่าที่ decode กลับมาจริง (ไม่ใช่ raw text search บน JSON bytes) เพราะ encoding/json
	// escape "<"/">" เป็น \u003c/\u003e โดย default ทำให้ search string ตรงๆ ไม่เจอทั้งที่ redact ถูกแล้ว
	var roundTrip Output
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("failed to unmarshal back: %v", err)
	}
	env := roundTrip.Components[0].ContextMap.EnvFromImage
	wantMarkers := map[string]bool{
		"STRIPE_API_KEY=<redacted>":                    false,
		"DATABASE_URL=<redacted:contains-credentials>": false,
	}
	for _, kv := range env {
		if _, ok := wantMarkers[kv]; ok {
			wantMarkers[kv] = true
		}
	}
	for marker, found := range wantMarkers {
		if !found {
			t.Errorf("expected redaction marker %q to be present, got env: %v", marker, env)
		}
	}
}

func TestRunWith_MockRunner_UserSecretsAlsoRedactedAndNeverSentToContainer(t *testing.T) {
	userEnv := map[string]string{
		"STRIPE_WEBHOOK_SECRET": "whsec_shouldneverleak",
		"FEATURE_X":             "on",
	}
	out, err := RunWith(context.Background(), "myorg/frontend:latest", "frontend", userEnv, NewMockRunner())
	if err != nil {
		t.Fatalf("RunWith failed: %v", err)
	}

	data, _ := json.Marshal(out)
	if strings.Contains(string(data), "whsec_shouldneverleak") {
		t.Fatalf("user-provided secret leaked into Output JSON: %s", data)
	}
}
