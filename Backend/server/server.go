// ประกอบ http.Server ของ Cluster-AI ทั้งตัว — จุดที่ Caesar-Cluster คุยด้วยจริงตอน production (ต่างจาก cmd/demo)
package server

import (
	"log"
	"net/http"
	"os"
	"time"

	api "custer-ai-backend/Api"
	"custer-ai-backend/sandbox_connector"
	"custer-ai-backend/store"

	sandbox "custer-ai-sandbox"
)

// New ประกอบ route ทั้งหมดด้วย Go 1.22+ ServeMux (รองรับ pattern แบบ "METHOD /path/{param}" ในตัว)
// ไม่พึ่ง router library ภายนอก — คงสไตล์ dependency น้อยของโปรเจกต์นี้ไว้เหมือนเดิม (มีแค่ gopkg.in/yaml.v3)
//
// route ทั้งหมด:
//
//	POST /api/review              — Caesar-Cluster ส่งคำขอตรวจ/แก้ service ใหม่เข้ามา (async, ตอบ 202 ทันที)
//	GET  /api/review/{request_id} — Caesar-Cluster poll สถานะของคำขอ
//	POST /api/deploy              — Caesar-Cluster frontend ส่ง docker_url + env_vars (ผ่าน Sandbox จริง/mock)
//	GET  /api/deploy/{job_id}     — poll สถานะ deploy job
//	GET  /api/telemetry           — สถิติ latency/token/circuit breaker (ของเดิม ตอนนี้เพิ่งมีที่ทางจริง)
//	GET  /health                  — liveness probe
func New(reviewStore *store.Store, reviewRunner sandbox_connector.SandboxRunner, deployRunner sandbox.Runner) *http.Server {
	reviewAPI := api.NewReviewAPI(reviewStore, reviewRunner)
	deployStore := store.NewDeployStore()
	deployAPI := api.NewDeployAPI(deployStore, deployRunner)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/review", reviewAPI.HandleSubmit)
	mux.HandleFunc("GET /api/review/{request_id}", reviewAPI.HandleGet)
	mux.HandleFunc("POST /api/deploy", deployAPI.HandleSubmit)
	mux.HandleFunc("GET /api/deploy/{job_id}", deployAPI.HandleGet)
	mux.HandleFunc("GET /api/telemetry", api.HandleGetTelemetry)
	mux.HandleFunc("GET /health", handleHealth)

	handler := withLogging(withCORS(mux))

	return &http.Server{
		Addr:         ":8090",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

// withCORS อนุญาตให้ Caesar-Cluster backend เรียกข้ามพอร์ตได้
// ตั้งค่า CORS_ORIGIN env var เป็น domain จริงก่อน deploy (เช่น https://caesar.example.com)
// ถ้าไม่ตั้งจะเปิด * ไว้ (dev only)
func withCORS(next http.Handler) http.Handler {
	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}
