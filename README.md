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