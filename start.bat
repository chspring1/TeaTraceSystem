@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo ====================================================
echo  基于区块链的信阳毛尖茶叶全生命周期溯源系统
echo ====================================================
if exist "bin\teatrace.exe" (
  bin\teatrace.exe
) else (
  set CGO_ENABLED=0
  go run ./cmd/server
)
pause
