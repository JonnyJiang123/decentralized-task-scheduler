@echo off
chcp 65001 >nul

echo 正在停止任务调度系统服务...

:: 停止后端服务
taskkill /FI "WINDOWTITLE eq 任务调度系统-后端*" /F >nul 2>&1
taskkill /IM scheduler.exe /F >nul 2>&1

:: 停止前端服务
taskkill /FI "WINDOWTITLE eq 任务调度系统-前端*" /F >nul 2>&1

:: 停止Node进程（前端开发服务器）
for /f "tokens=5" %%a in ('netstat -aon ^| find ":5173" ^| find "LISTENING"') do (
    taskkill /F /PID %%a >nul 2>&1
)

echo [√] 服务已停止
pause
