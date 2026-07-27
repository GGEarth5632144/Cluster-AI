// Portal receiver — รับ docker_url + env_vars จาก Caesar-Cluster frontend เก็บไว้รอ sandbox
// ตอนนี้เป็น portal เพียว ยังไม่รัน deployment จริง (เพื่อนกำลังทำส่วน sandbox อยู่)
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"custer-ai-backend/models"
	"custer-ai-backend/store"
)

type DeployAPI struct {
	Store *store.DeployStore
}

func NewDeployAPI(s *store.DeployStore) *DeployAPI {
	return &DeployAPI{Store: s}
}

// HandleSubmit = POST /api/deploy
// รับ { service_name, docker_url, env_vars } สร้าง job แล้วตอบ 202 + job_id ทันที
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

	now := time.Now().UTC().Format(time.RFC3339)
	jobID := fmt.Sprintf("dpl-%x", time.Now().UnixNano())

	result := models.DeployResult{
		JobID:       jobID,
		ServiceName: req.ServiceName,
		DockerURL:   req.DockerURL,
		EnvVars:     req.EnvVars,
		Status:      models.StatusDeployReceived,
		Message:     "Deploy request received. Waiting for sandbox to process.",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	h.Store.Create(result)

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

func writeDeployError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
