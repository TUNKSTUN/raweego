FROM python:3.10-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# In a real environment, download piper binary or piper-tts
# RUN pip install piper-tts

COPY . .

EXPOSE 50051

CMD ["python", "main.py"]
