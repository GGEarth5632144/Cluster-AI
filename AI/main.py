# เซิร์ฟเวอร์หลักฝั่ง Python ทำหน้าที่รับคำขอจาก Go, สลับโหมดระหว่าง Mock และเรียกใช้งานโมเดลจริงผ่าน Ollama (Qwen / DeepSeek-R1) และสกัดโครงสร้าง JSON
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import uvicorn
import json
import re
import os
import requests

# MOCK_MODE=true  → ตอบ fixture สำเร็จรูป (dev/demo ไม่ต้องมี Ollama)
# MOCK_MODE=false → เรียก Ollama จริงผ่าน http://localhost:11434
MOCK_MODE = os.getenv("MOCK_MODE", "true").lower() == "true"

app = FastAPI(title="Custer AI Engine")

class PromptRequest(BaseModel):
    agent_type: str
    prompt_text: str

@app.post("/generate")
async def generate_response(req: PromptRequest):
    print(f"[AI Engine] Received request for: {req.agent_type}")
    
    if MOCK_MODE:
        return handle_mock_response(req.agent_type)
    else:
        return handle_real_llm_response(req.agent_type, req.prompt_text)

def handle_real_llm_response(agent_type: str, prompt_text: str):
    # กำหนดโมเดลตามหน้าที่
    if agent_type == "router":
        model_name = "qwen2.5-coder:7b"
        temperature = 0.1
    else:
        model_name = "deepseek-r1:7b" # ใช้ตัว 7B ทดสอบแทน 32B ไปก่อน
        temperature = 0.3

    # ส่ง Request ไปที่ API ของ Ollama ที่รันอยู่ในเครื่อง (พอร์ต 11434)
    ollama_url = "http://localhost:11434/api/generate"
    payload = {
        "model": model_name,
        "prompt": prompt_text,
        "stream": False,
        "temperature": temperature
    }

    try:
        response = requests.post(ollama_url, json=payload)
        response_data = response.json()
        raw_text = response_data.get("response", "")
        
        # สกัดเอาเฉพาะ JSON เพื่อส่งกลับไปให้ Go
        json_only = extract_json_from_text(raw_text)
        return {"response": json_only}
        
    except Exception as e:
        print(f"[Error] Failed to connect to Ollama: {e}")
        raise HTTPException(status_code=500, detail="Ollama connection failed")

def extract_json_from_text(text: str) -> str:
    match = re.search(r'\{.*\}', text, re.DOTALL)
    if match:
        return match.group(0)
    return text

def handle_mock_response(agent_type: str):
    # เติม Mock ให้ครบทั้ง 3 สมอง
    if agent_type == "router":
        return {"response": json.dumps({"target_agent": "backend_expert"})}
        
    elif agent_type == "expert":
        mock_expert_json = {
            "scratchpad": "วิเคราะห์จาก AI Engine แบบจำลอง (Mock)...",
            "proposed_fix": "func processUserData(user *User) {\n\tif user == nil { return }\n\tfmt.Println(user.Name)\n}",
            "justification": "ทำ Nil check ป้องกัน panic ตามหลัก Harmlessness"
        }
        return {"response": json.dumps(mock_expert_json)}
        
    elif agent_type == "evaluator":
        mock_evaluator_json = {
            "status": "approved",
            "feedback_insight": "ปลอดภัยจากช่องโหว่ ผ่านการประเมินเรียบร้อย"
        }
        return {"response": json.dumps(mock_evaluator_json)}
        
    raise HTTPException(status_code=400, detail=f"Unknown agent type: {agent_type}")

if __name__ == "__main__":
    print("--- Starting AI Engine (Connected to Ollama) ---")
    uvicorn.run(app, host="0.0.0.0", port=8000)