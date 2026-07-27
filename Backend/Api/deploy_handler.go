// รับ docker_url + env_vars จาก Caesar-Cluster frontend แล้วรันจริงผ่าน sandbox.RunWith เบื้องหลัง
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"custer-ai-backend/models"
	"custer-ai-backend/store"

	sandbox "custer-ai-sandbox"
)

type DeployAPI struct {
	Store  *store.DeployStore
	Runner sandbox.Runner // DockerRunner (ของจริง) หรือ MockRunner (จำลอง) — เลือกไว้ตอน start server
}

func NewDeployAPI(s *store.DeployStore, runner sandbox.Runner) *DeployAPI {
	return &DeployAPI{Store: s, Runner: runner}
}

// HandleSubmit = POST /api/deploy
// รับ { service_name, docker_url, env_vars, role? } สร้าง job ตอบ 202 + job_id ทันที แล้วรัน sandbox เบื้องหลัง
func (h *DeployAPI) HandleSubmit(w http.ResponseWriter, r *http.Request) {
	var req models.DeployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDeployError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.DockerURL == "" {
		writeDeployError(w, http.StatusBadRequest, "docker_url is required")
		return
	}
	if req.ServiceName == "" {
		req.ServiceName = "unnamed-service"
	}
	if req.EnvVars == nil {
		req.EnvVars = map[string]string{}
	}
	if req.Role == "" {
		req.Role = "unspecified"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	jobID := fmt.Sprintf("dpl-%x", time.Now().UnixNano())

	result := models.DeployResult{
		JobID:       jobID,
		ServiceName: req.ServiceName,
		DockerURL:   req.DockerURL,
		EnvVars:     req.EnvVars,
		Status:      models.StatusDeployReceived,
		Message:     "Deploy request received. Starting sandbox test...",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	job := h.Store.Create(result)

	// รันเบื้องหลังด้วย context ของตัวเอง ไม่ผูกกับ request context (จะโดน cancel ทันทีที่ตอบ response กลับไปแล้ว)
	go h.runSandbox(context.Background(), job, req)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(result)
}

// HandleGet = GET /api/deploy/{job_id}
// Caesar-Cluster frontend poll ดูสถานะ
func (h *DeployAPI) HandleGet(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("job_id")
	job, ok := h.Store.Get(jobID)
	if !ok {
		writeDeployError(w, http.StatusNotFound, "deploy job not found")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job.Snapshot())
}

// runSandbox รัน pipeline จริง (pull -> static inspect -> quarantine run -> merge JSON) ผ่าน h.Runner ที่เลือกไว้
// ตอน start server แล้วอัปเดตสถานะเข้า job ที่ store เก็บไว้ตลอดทาง — GET /api/deploy/{job_id} เห็นความคืบหน้าแบบ real-time
func (h *DeployAPI) runSandbox(ctx context.Context, job *store.DeployJob, req models.DeployRequest) {
	job.Update(func(r *models.DeployResult) {
		r.Status = models.StatusDeployProcessing
		r.Message = "Pulling image and running in sandbox..."
	})

	output, err := sandbox.RunWith(ctx, req.DockerURL, req.Role, req.EnvVars, h.Runner)
	if err != nil {
		job.Update(func(r *models.DeployResult) {
			r.Status = models.StatusDeployFailed
			r.Message = fmt.Sprintf("sandbox error: %v", err)
		})
		return
	}

	job.Update(func(r *models.DeployResult) {
		r.SandboxOutput = output
		if len(output.Components) > 0 && output.Components[0].Runtime.ErrorLog != "" {
			r.Status = models.StatusDeployFailed
			r.Message = "Sandbox test found errors — see sandbox_output.components[0].runtime.error_log"
		} else {
			r.Status = models.StatusDeployDone
			r.Message = "Sandbox test passed"
		}
	})
}

func writeDeployError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
