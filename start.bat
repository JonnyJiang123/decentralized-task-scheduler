@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo ========================================
echo   任务调度系统 - 一键启动
echo ========================================

:: 检查Go是否安装
where go >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] 未找到 Go 环境
    echo 请先安装 Go 1.21+ 版本
    pause
    exit /b 1
)

:: 编译服务
echo [1/2] 编译服务...
go build -o .\bin\scheduler.exe .\cmd\scheduler
if %errorlevel% neq 0 (
    echo [错误] 编译失败
    pause
    exit /b 1
)
echo [√] 编译完成

:: 创建必要目录
if not exist "logs" mkdir logs
if not exist "data" mkdir data

:: 启动服务
echo [2/2] 启动服务...
echo.

:: 启动服务
echo 启动调度服务 (端口 3000)...
start "任务调度系统" .\bin\scheduler.exe

:: 等待服务启动
timeout /t 2 /nobreak >nul

echo.
echo ========================================
echo [√] 服务启动成功！
echo ========================================
echo.
echo 访问地址: http://localhost:3000
echo.
echo 按任意键退出（服务将继续运行在后台）
echo 要停止服务，请关闭服务窗口或运行 stop.bat
echo.
pause
