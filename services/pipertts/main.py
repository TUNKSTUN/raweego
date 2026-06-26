import asyncio
import logging
import grpc
import wave
import io
import sys
import os

# Add proto to sys.path so the generated code can resolve imports properly
sys.path.append(os.path.join(os.path.dirname(__file__), 'proto'))

import engine_pb2
import engine_pb2_grpc

class NeuralEngineService(engine_pb2_grpc.NeuralEngineServiceServicer):
    async def SynthesizeAudio(self, request, context):
        logging.info(f"SynthesizeAudio request for chunk: {request.chunk_id} with voice: {request.voice_id}")
        
        piper_exe = os.path.join(os.path.dirname(__file__), "piper", "piper.exe")
        model_path = os.path.join(os.path.dirname(__file__), "models", f"{request.voice_id}.onnx")
        
        if not os.path.exists(piper_exe):
            logging.error(f"Piper binary not found at {piper_exe}")
            return
        if not os.path.exists(model_path):
            logging.error(f"Model not found at {model_path}")
            return

        import subprocess
        
        # Start Piper process asynchronously, outputting raw wav to stdout
        process = await asyncio.create_subprocess_exec(
            piper_exe, "--model", model_path, "--output_raw",
            "--length_scale", "1.2",
            stdin=asyncio.subprocess.PIPE,
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.PIPE
        )
        
        # Write text to stdin and close it so Piper starts processing
        process.stdin.write(request.text.encode('utf-8'))
        process.stdin.write(b'\n')
        await process.stdin.drain()
        process.stdin.close()
        
        sequence_number = 0
        while True:
            # Stream directly from stdout
            chunk = await process.stdout.read(4096)
            if not chunk:
                break
            yield engine_pb2.SynthesizeResponse(
                audio_chunk=chunk,
                sequence_number=sequence_number,
                timings=[]
            )
            sequence_number += 1
            
        await process.wait()
        
        if process.returncode != 0:
            err_out = await process.stderr.read()
            logging.error(f"Piper failed with exit code {process.returncode}: {err_out.decode('utf-8')}")
            return
    async def CloneVoice(self, request, context):
        return engine_pb2.CloneVoiceResponse(
            voice_id="cloned_voice_123",
            success=True
        )

async def serve():
    server = grpc.aio.server()
    engine_pb2_grpc.add_NeuralEngineServiceServicer_to_server(NeuralEngineService(), server)
    listen_addr = '[::]:50051'
    server.add_insecure_port(listen_addr)
    logging.info(f"Starting gRPC server on {listen_addr}")
    await server.start()
    await server.wait_for_termination()

if __name__ == '__main__':
    logging.basicConfig(level=logging.INFO)
    asyncio.run(serve())
