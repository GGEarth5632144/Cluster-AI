// เก็บ DeployJob ในหน่วยความจำ — portal รอรับข้อมูลจาก Caesar-Cluster frontend ก่อน sandbox พร้อม
package store

import (
	"sync"
	"time"

	"custer-ai-backend/models"
)

type DeployJob struct {
	mu     sync.Mutex
	result models.DeployResult
}

func (j *DeployJob) Update(fn func(r *models.DeployResult)) {
	j.mu.Lock()
	defer j.mu.Unlock()
	fn(&j.result)
	j.result.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

func (j *DeployJob) Snapshot() models.DeployResult {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.result
}

type DeployStore struct {
	mu   sync.RWMutex
	jobs map[string]*DeployJob
}

func NewDeployStore() *DeployStore {
	return &DeployStore{jobs: make(map[string]*DeployJob)}
}

func (s *DeployStore) Create(result models.DeployResult) *DeployJob {
	job := &DeployJob{result: result}
	s.mu.Lock()
	s.jobs[result.JobID] = job
	s.mu.Unlock()
	return job
}

func (s *DeployStore) Get(jobID string) (*DeployJob, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[jobID]
	return job, ok
}
