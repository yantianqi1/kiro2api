package config

import (
	"os"
	"strconv"
)

// ModelMap 模型映射表
// Kiro 0.8.0 官方支持的模型（直接透传）
var ModelMap = map[string]string{
	"auto":                "auto",
	"claude-sonnet-4":     "claude-sonnet-4",
	"claude-sonnet-4.5":   "claude-sonnet-4.5",
	"claude-haiku-4.5":    "claude-haiku-4.5",
	"claude-opus-4.5":     "claude-opus-4.5",
	"claude-opus-4.6":     "claude-opus-4.6",
	"deepseek-v3.2":       "deepseek-v3.2",
	"minimax-m2.1":        "minimax-m2.1",
	"qwen3-coder-next":    "qwen3-coder-next",
}

// RefreshTokenURL 刷新token的URL (social方式)
const RefreshTokenURL = "https://prod.us-east-1.auth.desktop.kiro.dev/refreshToken"

// IdcRefreshTokenURL IdC认证方式的刷新token URL
const IdcRefreshTokenURL = "https://oidc.us-east-1.amazonaws.com/token"

// CodeWhispererURL CodeWhisperer API的URL (Kiro 0.8.0 新端点)
const CodeWhispererURL = "https://q.us-east-1.amazonaws.com/generateAssistantResponse"

// MaxToolDescriptionLength 工具描述的最大长度（字符数）
// 可通过环境变量 MAX_TOOL_DESCRIPTION_LENGTH 配置，默认 10000
var MaxToolDescriptionLength = getEnvIntWithDefault("MAX_TOOL_DESCRIPTION_LENGTH", 10000)

// getEnvIntWithDefault 获取整数类型环境变量（带默认值）
func getEnvIntWithDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
