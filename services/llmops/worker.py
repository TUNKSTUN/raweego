import os
from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from typing import Optional
from groq import AsyncGroq
import json

client = None

@asynccontextmanager
async def lifespan(app: FastAPI):
    global client
    api_key = os.environ.get("GROQ_KEY")
    if api_key:
        client = AsyncGroq(api_key=api_key)
        print("Groq client initialized")
    else:
        print("WARNING: GROQ_KEY not set. Service will return 500s.")
    yield

app = FastAPI(lifespan=lifespan)

class LLMRequest(BaseModel):
    title: Optional[str] = ""
    text: Optional[str] = ""
    action: str
    summary_type: Optional[str] = "full"
    summary: Optional[str] = ""
    question: Optional[str] = ""
    content_type: Optional[str] = "flashcards"

@app.post("/")
async def process_llm(req: LLMRequest):
    if client is None:
        raise HTTPException(status_code=500, detail="GROQ_KEY environment variable not set")
    
    system_prompt = ""
    user_prompt = ""
    
    if req.action == "insights":
        system_prompt = "You are a highly analytical document summarization agent. Be extremely concise."
        user_prompt = f"Summarize the following document titled '{req.title}' in 1 short paragraph. Highlight the core thesis.\n\nText:\n{req.text}"
    elif req.action == "insights_research":
        system_prompt = "You are a research assistant. Be extremely concise."
        user_prompt = f"Based on the title '{req.title}' and the summary below, provide a 1-paragraph research context explaining the topic's background and relevance.\n\nSummary:\n{req.summary}"
    elif req.action == "explain":
        system_prompt = "You are a helpful tutor."
        user_prompt = f'Explain the following text simply and clearly, as if you are teaching it to a high school student:\n\n"{req.text}"'
    elif req.action == "ask":
        system_prompt = "You are a document Q&A assistant. Always ground your answers in the provided context and keep answers very brief."
        user_prompt = f'You are a helpful document assistant. Answer the following question using ONLY the provided context. Keep your answer under 3 sentences.\nIf the answer is not in the context, say "This information is not available in the document."\n\nContext:\n{req.text}\n\nQuestion: {req.question}\n\nReturn ONLY valid JSON:\n{{"answer": "...", "confidence": "high|medium|low", "references": ["relevant sentence 1"]}}'
    elif req.action == "study":
        if req.content_type == "mcq":
            system_prompt = "You are an expert exam question creator."
            user_prompt = f'Create 10 multiple-choice questions from the document "{req.title}".\nReturn ONLY valid JSON:\n{{"items": [{{"question": "...", "options": ["A) ...", "B) ...", "C) ...", "D) ..."], "answer": "A", "explanation": "..."}}]}}\n\nText: {req.text}'
        elif req.content_type == "interview":
            system_prompt = "You are a senior technical interviewer."
            user_prompt = f'Generate 15 interview questions (mix of conceptual, applied, and situational) based on the document "{req.title}".\nReturn ONLY valid JSON:\n{{"items": [{{"question": "...", "difficulty": "easy|medium|hard", "sample_answer": "..."}}]}}\n\nText: {req.text}'
        else: # flashcards
            system_prompt = "You are a study coach specializing in active recall techniques."
            user_prompt = f'Generate 10 flashcards from the document "{req.title}".\nReturn ONLY valid JSON:\n{{"items": [{{"front": "...", "back": "..."}}]}}\n\nText: {req.text}'
    elif req.action == "summary":
        system_prompt = "You are a professional summarizer."
        user_prompt = f"Provide a {req.summary_type} summary of the document '{req.title}'.\n\nText:\n{req.text}"
    else:
        raise HTTPException(status_code=400, detail=f"Unknown action: {req.action}")

    try:
        response = await client.chat.completions.create(
            model="llama-3.1-8b-instant",
            messages=[
                {"role": "system", "content": system_prompt},
                {"role": "user", "content": user_prompt}
            ],
            temperature=0.2,
            max_tokens=500,
        )
        content = response.choices[0].message.content
        
        # We try to parse it as JSON if the prompt asked for JSON
        if "Return ONLY valid JSON" in user_prompt:
            try:
                # If the LLM returned code blocks, strip them
                clean_content = content.strip().strip("```json").strip("```").strip()
                parsed = json.loads(clean_content)
                return parsed
            except Exception:
                return {"text": content}
                
        return {"text": content}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@app.get("/health")
def health():
    return {"status": "ok", "service": "llmops", "groq_ready": client is not None}
