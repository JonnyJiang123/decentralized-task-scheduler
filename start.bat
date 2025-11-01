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

:: 检查Node.js是否安装
where node >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] 未找到 Node.js 环境
    echo 请先安装 Node.js 16+ 版本
    pause
    exit /b 1
)

:: 编译后端
echo [1/3] 编译后端服务...
go build -o .\bin\scheduler.exe .\cmd\scheduler
if %errorlevel% neq 0 (
    echo [错误] 后端编译失败
    pause
    exit /b 1
)
echo [√] 后端编译完成

:: 安装前端依赖
echo [2/3] 安装前端依赖...
cd web
if not exist "node_modules" (
    call npm install
    if %errorlevel% neq 0 (
        echo [错误] 前端依赖安装失败
        cd ..
        pause
        exit /b 1
    )
)
echo [√] 前端依赖已安装
cd ..

:: 创建日志目录
if not exist "logs" mkdir logs

:: 启动服务
echo [3/3] 启动服务...
echo.

:: 启动后端（后台运行）
echo 启动后端服务 (端口 3000)...
start "任务调度系统-后端" /min .\bin\scheduler.exe

:: 等待后端启动
timeout /t 2 /nobreak >nul

:: 启动前端开发服务器
echo 启动前端服务 (端口 5173)...
cd web
start "任务调度系统-前端" cmd /k "npm run dev"
cd ..

echo.
echo ========================================
echo [√] 服务启动成功！
echo ========================================
echo.
echo 后端 API: http://localhost:3000
echo 前端页面: http://localhost:5173
echo.
echo 按任意键退出（服务将继续运行在后台）
echo 要停止服务，请关闭对应的命令行窗口
echo.
pause
