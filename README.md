# Custer AI System

## Project Directory Structure

```text
CUSTER AI/
├── AI/
│   ├── main.py
│   └── requirements.txt
├── Backend/
│   ├── agents/
│   │   ├── evaluator.go
│   │   ├── expert.go
│   │   └── router.go
│   ├── Api/
│   │   └── telemetry_handler.go
│   ├── memory/
│   │   └── rag.go
│   ├── models/
│   │   └── types.go
│   ├── orchestrator/
│   │   └── workflow.go
│   ├── preflight/
│   │   └── analyzer.go
│   ├── sandbox_connector/
│   │   └── mock_runner.go
│   ├── telemetry/
│   │   └── tracker.go
│   ├── go.mod
│   ├── go.sum
│   └── main.go
└── Sandbox/
    ├── docker-compose.yml
    ├── mock_error.json
    └── post_mortem_db.json

```
นี่คือการเรียบเรียงและขยายความ Data Flow ของคุณให้ออกมาเป็นรูปแบบเอกสารทางเทคนิคที่ดูเป็นมืออาชีพ ชัดเจน และอ่านง่ายครับ:

---

### Custer AI: System Data Flow Architecture

```text
[ Go Backend ] 
   │  (1. Pack Prompt, Context Map, & Payload)
   ▼ -- (HTTP POST) -->
[ Python AI Engine ]
   │  (2. Parse Request & Feed to LLM / Model)
   ▼
[ LLM / Model ]
   │  (3. Generate Reasoning & Feedback)
   ▼ -- (AI Response) -->
[ Python AI Engine ]
   │  (4. Format as JSON & Return HTTP Response)
   ▼ -- (HTTP Response) -->
[ Go Backend ] 
      └── (5. Evaluate, Trigger Circuit Breaker, Update RAG Memory & Loop)

```

---

### รายละเอียดขั้นตอนการไหลของข้อมูล (Data Flow Steps)

1. **Go Backend (Payload Preparation):**
รวบรวมและประกอบร่างข้อมูลทั้งหมด ซึ่งประกอบด้วย **Prompt** (ที่ผสาน Persona และกฎทางวิศวกรรม), **Context Map** (ที่สแกนสดๆ จากไฟล์ตั้งค่าระบบ), และ **Error Log** แล้วส่งผ่าน HTTP POST ไปยังฝั่ง Python
2. **Python AI Engine (Ingestion):**
รับก้อนข้อมูลผ่าน HTTP Request ทำการตรวจสอบความถูกต้อง และเตรียมข้อมูลเพื่อส่งต่อไปยังสมองกล AI (ไม่ว่าจะเป็นโหมดจำลองหรือ Ollama โมเดลจริง)
3. **AI Processing (Reasoning):**
โมเดล AI ทำการคิดวิเคราะห์ปัญหาตามบทบาทและบริบทของระบบที่ได้รับมา แล้วสร้างผลลัพธ์หรือข้อเสนอแนะกลับมา
4. **Python AI Engine (Serialization):**
รับผลลัพธ์จากโมเดล AI มาแปลงให้อยู่ในรูปแบบโครงสร้าง JSON ที่กำหนด แล้วส่งกลับไปให้ฝั่ง Go ผ่าน HTTP Response
5. **Go Backend (Orchestration & Loop):**
รับข้อมูลกลับมาเพื่อประเมินผลผ่านสมองส่วนต่างๆ ทำการรัน Dry-Run, ตรวจสอบเงื่อนไขความปลอดภัย, บันทึกความจำระยะยาว (RAG Memory), และตัดสินใจว่าจะจบการทำงานหรือวนลูปแก้ปัญหาใหม่ด้วยระบบ Circuit Breaker
---

## Current Compilation Issues & Immediate Action (Task 1)

Resolving compilation errors in the Go agent modules where variables are undefined or out of scope:

* **Error Output:**
```text
# custer-ai-backend/agents
agents\evaluator.go:44:40: undefined: alert
agents\evaluator.go:76:30: undefined: responseText
agents\expert.go:93:30: undefined: responseText
agents\router.go:80:30: undefined: responseText

```


* **Resolution Plan:**
* Inject or map the `alert` context properly into `evaluator.go`.
* Define and assign `responseText` correctly when reading HTTP response payloads across `evaluator.go`, `expert.go`, and `router.go`.



---

## Roadmap & Next Steps (Task 2)

1. **Real LLM Integration:**
* Switch `MOCK_MODE = False` in `AI/main.py` to enable actual communication with local models via Ollama (using Qwen and DeepSeek-R1).


2. **Prompt Refinement:**
* Tune and optimize system prompts for the Router, Expert, and Evaluator agents to enhance reasoning accuracy and JSON structuring.


3. **Communication Contract Validation:**
* Verify that JSON payloads exchanged between the Go backend and Python AI Engine strictly conform to expected models to prevent parsing exceptions.


4. **Data Adjustment & Fine-Tuning:**
* Adjust telemetry tracking, metrics calculation, and memory retrieval logic for production readiness.
