@echo off
echo Generating Protobufs for Kotlin Connect...

REM Ensure buf is installed (https://buf.build/docs/installation)
REM Run this from the android-app directory

REM Create buf.gen.yaml dynamically
echo version: v1 > buf.gen.yaml
echo plugins: >> buf.gen.yaml
echo   - plugin: buf.build/protocolbuffers/kotlin:v25.1 >> buf.gen.yaml
echo     out: app/src/main/java >> buf.gen.yaml
echo   - plugin: buf.build/connectrpc/kotlin:v0.3.1 >> buf.gen.yaml
echo     out: app/src/main/java >> buf.gen.yaml

echo Running buf generate...
cd ..\backend
buf generate --template ..\android-app\buf.gen.yaml
cd ..\android-app

echo Done! The Connect-Kotlin classes have been written to app/src/main/java.
