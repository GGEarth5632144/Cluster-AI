package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// pullTimeout / runTimeout แยกกันเพราะ pull image ใหญ่ๆ อาจกินเวลานานกว่าการรันทดสอบเองมาก
const (
	pullTimeout = 2 * time.Minute
	runTimeout  = 20 * time.Second
)

// DockerRunner = ของจริง เรียก `docker` CLI ตรงๆ ผ่าน os/exec — ต้องมี Docker daemon ให้คุยด้วยจริง
// (ถ้า Docker host แยกเครื่อง ตั้ง DOCKER_HOST env ก่อนรันโปรเซสนี้ docker CLI จะอ่านเองอัตโนมัติ)
type DockerRunner struct{}

func (DockerRunner) Pull(ctx context.Context, image string) error {
	ctx, cancel := context.WithTimeout(ctx, pullTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "pull", image)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (DockerRunner) Inspect(ctx context.Context, image string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", "inspect", image)
	return cmd.Output()
}

func (DockerRunner) RunContainer(ctx context.Context, image string, envArgs []string) (ContainerResult, error) {
	runCtx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()

	args := []string{
		"run", "--rm",
		"--network=none", // ปิดกั้น Egress Traffic ตามที่ออกแบบไว้ (ห้ามแอบโหลดข้อมูลแปลกปลอม)
		"--memory=256m",
		"--cpus=0.5",
	}
	args = append(args, envArgs...)
	args = append(args, image)

	cmd := exec.CommandContext(runCtx, "docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()

	if runCtx.Err() == context.DeadlineExceeded {
		return ContainerResult{TimedOut: true}, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return ContainerResult{ExitCode: exitErr.ExitCode(), Stderr: stderr.String()}, nil
	}
	if err != nil {
		return ContainerResult{}, err // ตัว docker command เองรันไม่ได้เลย (เช่น หา docker ไม่เจอ)
	}
	return ContainerResult{ExitCode: 0, Stderr: stderr.String()}, nil
}
