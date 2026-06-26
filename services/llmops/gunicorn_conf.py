import multiprocessing
import os

# LLMOps can be both CPU and Memory intensive (e.g., loading embedding models).
# We default to CPU cores, but this might need to be constrained if running large LLMs locally.
workers = int(os.getenv("WORKERS", multiprocessing.cpu_count()))

worker_class = "uvicorn.workers.UvicornWorker"

bind = "0.0.0.0:8001"

# LLM inference / long document processing can easily exceed 5 minutes.
timeout = int(os.getenv("TIMEOUT", 600))
keepalive = 5

accesslog = "-"
errorlog = "-"
loglevel = os.getenv("LOG_LEVEL", "info")
