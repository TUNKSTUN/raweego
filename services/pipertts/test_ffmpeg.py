import subprocess
import wave

piper_exe = r"c:\dev\raweego\services\pipertts\piper\piper.exe"
model_path = r"c:\dev\raweego\services\pipertts\models\en_US-lessac-medium.onnx"

piper_proc = subprocess.Popen(
    [piper_exe, "--model", model_path, "--output_raw"],
    stdin=subprocess.PIPE,
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE
)

ffmpeg_proc = subprocess.Popen(
    ["ffmpeg", "-y", "-f", "s16le", "-ar", "22050", "-ac", "1", "-i", "pipe:0", "-c:a", "libopus", "-b:a", "32k", "-f", "opus", "test.opus"],
    stdin=piper_proc.stdout,
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE
)

piper_proc.stdin.write(b"Hello world. This is a test of the audio quality to see if it is muffled.\n")
piper_proc.stdin.close()
out, err = ffmpeg_proc.communicate()
print("Done ffmpeg")
