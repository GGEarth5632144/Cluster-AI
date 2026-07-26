// ววิเคราะห์เชิงสถิติ (Static Analyzer) ทำหน้าที่สแกนไฟล์ตั้งค่าเพื่อสร้าง Context Map อัตโนมัติ
package preflight

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// โครงสร้างสำหรับเก็บข้อมูล Docker Compose เบื้องต้น
type DockerCompose struct {
	Services map[string]Service `yaml:"services"`
}

type Service struct {
	Image       string   `yaml:"image"`
	Ports       []string `yaml:"ports"`
	Environment []string `yaml:"environment"`
}

// GenerateContextMap อ่านไฟล์ YAML จาก path แล้วส่งต่อให้ GenerateContextMapFromYAML — ใช้กับ cmd/demo
// ที่มีไฟล์ docker-compose.yml อยู่บนดิสก์จริง
func GenerateContextMap(yamlPath string) (string, error) {
	fmt.Println("[Pre-Flight] กำลังสแกนและวิเคราะห์โครงสร้างไฟล์ตั้งค่าระบบ...")

	fileData, err := os.ReadFile(yamlPath)
	if err != nil {
		return "", fmt.Errorf("failed to read compose file: %w", err)
	}
	return GenerateContextMapFromYAML(string(fileData))
}

// GenerateContextMapFromYAML แปลงเนื้อหา YAML ที่ได้มาตรงๆ (ไม่ต้องมีไฟล์บนดิสก์) เป็น JSON Context Map
// ใช้กับ flow ของ HTTP review job (cmd/server) ที่ Caesar-Cluster ส่ง compose_yaml มาเป็น string ในตัว request เลย
func GenerateContextMapFromYAML(yamlContent string) (string, error) {
	var compose DockerCompose
	if err := yaml.Unmarshal([]byte(yamlContent), &compose); err != nil {
		return "", fmt.Errorf("failed to parse yaml: %w", err)
	}

	// สรุปข้อมูลโครงสร้างระบบให้อยู่ในรูปแบบที่ AI เข้าใจง่าย (Context Map)
	contextSummary := map[string]interface{}{
		"architecture_type": "Docker Compose Microservices",
		"total_services":    len(compose.Services),
		"services":          compose.Services,
	}

	jsonBytes, err := json.MarshalIndent(contextSummary, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal context map: %w", err)
	}

	fmt.Println("[Pre-Flight] สร้าง Context Map อัตโนมัติสำเร็จ!")
	return string(jsonBytes), nil
}
