@echo off
chcp 65001 >nul

echo 正在停止任务调度系统服务...

:: 停止服务
taskkill /FI "WINDOWTITLE eq 任务调度系统*" /F >nul 2>&1
taskkill /IM scheduler.exe /F >nul 2>&1

echo [√] 服务已停止
pause
