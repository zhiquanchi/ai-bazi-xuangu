@echo off
echo 启动 AI八字选股系统后端...
cd /d %~dp0backend
if not exist .env (
    copy .env.example .env
    echo 已创建 .env 文件，请编辑填入 OPENAI_API_KEY
    notepad .env
)
go run cmd/server/main.go
