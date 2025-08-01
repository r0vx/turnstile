#!/bin/bash

# Turnstile 调试测试脚本

echo "🧪 Turnstile 调试测试脚本"
echo "=========================="

# 检查服务是否运行
echo "📡 检查服务状态..."
if ! curl -s http://localhost:3001/health > /dev/null; then
    echo "❌ 服务未运行，请先启动服务"
    echo "   运行: PORT=3001 ./cf-clearance-scraper-go"
    exit 1
fi
echo "✅ 服务正在运行"

# 测试 Turnstile MIN 模式
echo ""
echo "🎯 测试 Turnstile MIN 模式"
echo "-------------------------"

# 使用一个已知的 Turnstile 测试站点
TEST_URL="https://challenges.cloudflare.com/turnstile/v0/siteverify"
SITE_KEY="0x4AAAAAAADnPIDROlWd_wGb"  # Cloudflare 的测试 site key

echo "📝 请求参数:"
echo "   URL: $TEST_URL"
echo "   Site Key: $SITE_KEY"
echo ""

echo "🚀 发送请求..."
RESPONSE=$(curl -s -X POST http://localhost:3001/cf-clearance-scraper \
  -H "Content-Type: application/json" \
  -d "{
    \"mode\": \"turnstile-min\",
    \"url\": \"$TEST_URL\",
    \"siteKey\": \"$SITE_KEY\"
  }")

echo "📋 响应:"
echo "$RESPONSE" | jq . 2>/dev/null || echo "$RESPONSE"

# 检查响应状态
if echo "$RESPONSE" | grep -q '"code":200'; then
    echo ""
    echo "🎉 测试成功！"
    TOKEN=$(echo "$RESPONSE" | jq -r '.token' 2>/dev/null)
    if [ "$TOKEN" != "null" ] && [ -n "$TOKEN" ]; then
        echo "✅ 获得 Token: ${TOKEN:0:50}..."
    fi
else
    echo ""
    echo "❌ 测试失败"
    ERROR=$(echo "$RESPONSE" | jq -r '.error' 2>/dev/null)
    if [ "$ERROR" != "null" ] && [ -n "$ERROR" ]; then
        echo "🔍 错误信息: $ERROR"
    fi
fi

echo ""
echo "📊 调试建议:"
echo "1. 检查服务日志中的详细错误信息"
echo "2. 确认 Chrome 浏览器已正确安装"
echo "3. 检查网络连接是否正常"
echo "4. 尝试不同的测试 URL"

echo ""
echo "🔧 常用调试命令:"
echo "   查看服务日志: tail -f /path/to/logfile"
echo "   检查进程: ps aux | grep cf-clearance"
echo "   检查端口: lsof -i :3001"
