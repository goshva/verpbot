#!/bin/bash

echo "🚀 Building and running Telegram bot..."

# Очищаем кэш модулей
echo "🧹 Cleaning module cache..."
#go clean -modcache

# Устанавливаем зависимости
echo "📦 Installing dependencies..."
#go mod tidy

# Собираем проект
echo "🔨 Building project..."
go build -o bin/bot ./cmd/bot

if [ $? -eq 0 ]; then
    echo "✅ Build successful!"
    
    # Запускаем бота
    echo "🤖 Starting bot..."
    ./bin/bot
else
    echo "❌ Build failed!"
    exit 1
fi