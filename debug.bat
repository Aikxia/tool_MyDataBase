@echo off

REM 启动后端（main.py）的调试模式
start cmd /k "python main.py"

REM 等待一段时间以确保后端应用程序已经启动
timeout /t 5

REM 启动前端（yarn dev）
echo Starting frontend with yarn dev...
cd path_to_your_frontend_directory  REM 替换为你的前端项目目录
start cmd /k "yarn dev"
