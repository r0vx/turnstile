# cf-clearance-scraper-go

Cloudflare Turnstile bypass service implemented in Go using puppeteer-real-browser-go library.

## 功能特性

✅ **Turnstile MIN Mode** - 使用虚拟页面快速获取 Turnstile token
✅ **Turnstile MAX Mode** - 使用完整页面加载获取 Turnstile token  
✅ **Source Extraction** - 获取页面源码，绕过 Cloudflare 保护
✅ **WAF Session** - 提取 WAF 会话信息（cookies 和 headers）
✅ **CF Clearance** - 获取 cf_clearance cookie
✅ **Anti-Detection** - 集成 puppeteer-real-browser-go 反检测技术
✅ **Auto-Clicking** - 自动检测并点击 Turnstile 验证框
✅ **Proxy Support** - 支持代理服务器配置
✅ **RESTful API** - 提供 HTTP API 接口

## 技术栈

- **核心库**: [puppeteer-real-browser-go](https://github.com/r0vx/puppeteer-real-browser) 
- **参考实现**: /Users/rowei/Develop/node/cf-clearance-scraper
- **Go版本**: 1.23+
- **Web框架**: Gin

## API 接口

### POST /cf-clearance-scraper

**Turnstile MIN Mode:**
```json
{
  "url": "https://nopecha.com/demo/turnstile",
  "siteKey": "0x4AAAAAAADnPIDROrmt1Wwj",
  "mode": "turnstile-min"
}
```

**Turnstile MAX Mode:**
```json
{
  "url": "https://nopecha.com/demo/turnstile", 
  "siteKey": "0x4AAAAAAADnPIDROrmt1Wwj",
  "mode": "turnstile-max"
}
```

**Source Mode:**
```json
{
  "url": "https://example.com",
  "mode": "source"
}
```

**WAF Session Mode:**
```json
{
  "url": "https://example.com",
  "mode": "waf-session"
}
```

**CF Cookie Mode:**
```json
{
  "url": "https://example.com",
  "mode": "cfcookie"
}
```

**成功响应示例:**

Turnstile:
```json
{
  "code": 200,
  "token": "0.Ab8dMHdUeEkwVEF4QUFBQUFOREVRTGFpV01Ma1FrSUJLNEpfNUJoN0d..."
}
```

Source:
```json
{
  "code": 200,
  "source": "<!DOCTYPE html><html>...</html>"
}
```

WAF Session:
```json
{
  "code": 200,
  "cookies": [...],
  "headers": {...}
}
```

CF Cookie:
```json
{
  "code": 200,
  "cfClearance": "abc123def456..."
}
```

## 运行说明

1. **构建项目**
   ```bash
   go build -o cf-clearance-scraper-go
   ```

2. **启动服务**  
   ```bash
   ./cf-clearance-scraper-go
   ```

3. **测试功能**
   ```bash
   # 独立测试
   go run test_turnstile_real_browser.go
   
   # HTTP API 测试
   go run test_server.go
   ```

## 实现特点

- **完全移除 go-rod**: 全部服务使用 puppeteer-real-browser-go 重新实现
- **MIN vs MAX Mode**: MIN 模式使用虚拟页面更快，MAX 模式使用真实页面更稳定
- **智能点击**: 自动检测 Turnstile 元素并模拟人类点击行为
- **多模式支持**: 支持 Turnstile、源码提取、WAF 会话、CF Cookie 等模式
- **错误恢复**: 完善的错误处理和超时机制
- **资源管理**: 自动管理 Chrome 进程生命周期
