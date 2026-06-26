$ErrorActionPreference = "Stop"

$piperDir = "C:\dev\raweego\services\pipertts"
$modelsDir = "$piperDir\models"
$piperExe = "$piperDir\piper\piper.exe"

if (!(Test-Path $modelsDir)) {
    New-Item -ItemType Directory -Path $modelsDir | Out-Null
}

Write-Host "Checking for Piper TTS binary..."
if (!(Test-Path $piperExe)) {
    Write-Host "Downloading Piper for Windows..."
    $piperZip = "$piperDir\piper_windows_amd64.zip"
    Invoke-WebRequest -Uri "https://github.com/rhasspy/piper/releases/download/2023.11.14-2/piper_windows_amd64.zip" -OutFile $piperZip
    
    Write-Host "Extracting Piper..."
    Expand-Archive -Path $piperZip -DestinationPath $piperDir -Force
    Remove-Item $piperZip
    Write-Host "Piper downloaded and extracted successfully."
} else {
    Write-Host "Piper binary found."
}

$voices = @(
    "en_US-amy-medium",
    "en_GB-alan-medium",
    "en_US-ryan-medium",
    "en_US-libritts-high",
    "en_US-lessac-medium"
)

Write-Host "Downloading ONNX models..."
foreach ($voice in $voices) {
    # Replace dashes with underscores where needed by Piper HuggingFace convention
    # Actually Piper repo structure: en/en_US/amy/medium/en_US-amy-medium.onnx
    
    $parts = $voice.Split("-")
    $lang = $parts[0]
    $name = $parts[1]
    $quality = $parts[2]
    $langPrefix = $lang.Split("_")[0]

    $baseUrl = "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/$langPrefix/$lang/$name/$quality/$voice"

    $onnxFile = "$modelsDir\$voice.onnx"
    $jsonFile = "$modelsDir\$voice.onnx.json"

    if (!(Test-Path $onnxFile)) {
        Write-Host "Downloading $voice.onnx..."
        Invoke-WebRequest -Uri "$baseUrl.onnx" -OutFile $onnxFile
    } else {
        Write-Host "$voice.onnx already exists."
    }

    if (!(Test-Path $jsonFile)) {
        Write-Host "Downloading $voice.onnx.json..."
        Invoke-WebRequest -Uri "$baseUrl.onnx.json" -OutFile $jsonFile
    } else {
        Write-Host "$voice.onnx.json already exists."
    }
}

Write-Host "All downloads complete!"
