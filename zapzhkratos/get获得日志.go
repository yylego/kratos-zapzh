package zapzhkratos

import (
	"log/slog"

	"github.com/yylego/kratos-zap/zapkratos"
)

// Get奎沱日志 builds a *slog.Logger with the given message caption
// Wraps the underlying Zap and returns the created logger
//
// Get奎沱日志 使用给定的消息说明构造 *slog.Logger
// 包装底层匝普日志器并返回实例
func (A *T匝普日志) Get奎沱日志(msg说明 string) *slog.Logger {
	return zapkratos.NewSlogLogger(A.Get基本匝普().LOG, msg说明)
}

// New奎沱日志 builds a *slog.Logger with the given message caption
// Wraps the underlying Zap and returns the created logger
// Note: Same as Get奎沱日志, provided to match naming patterns
//
// New奎沱日志 使用给定的消息说明构造 *slog.Logger
// 包装底层匝普日志器并返回实例
// 注意：与 Get奎沱日志 相同，提供以匹配命名模式
func (A *T匝普日志) New奎沱日志(msg说明 string) *slog.Logger {
	return zapkratos.NewSlogLogger(A.Get基本匝普().LOG, msg说明)
}

// Get奎沱主簿 builds a *slog.Logger with the given message caption
// A nicely-named accessor that returns the same logger as Get奎沱日志
//
// Get奎沱主簿 使用给定的消息说明构造 *slog.Logger
// 跟 Get奎沱日志 返回同样的 logger，只是换个雅称
func (A *T匝普日志) Get奎沱主簿(msg说明 string) *slog.Logger {
	return A.Get奎沱日志(msg说明)
}

// New奎沱主簿 builds a *slog.Logger with the given message caption
// Note: Same as Get奎沱主簿, provided to match naming patterns
//
// New奎沱主簿 使用给定的消息说明构造 *slog.Logger
// 注意：与 Get奎沱主簿 相同，提供以匹配命名模式
func (A *T匝普日志) New奎沱主簿(msg说明 string) *slog.Logger {
	return A.Get奎沱日志(msg说明)
}

// Get奎沱秘书 builds a *slog.Logger with the given message caption
// Note: "秘书" is alternative name to "主簿" in Chinese
//
// Get奎沱秘书 使用给定的消息说明构造 *slog.Logger
// 注意："秘书"是"主簿"的备选中文名称
func (A *T匝普日志) Get奎沱秘书(msg说明 string) *slog.Logger {
	return A.Get奎沱日志(msg说明)
}

// New奎沱秘书 builds a *slog.Logger with the given message caption
// Note: "秘书" is alternative name to "主簿" in Chinese
//
// New奎沱秘书 使用给定的消息说明构造 *slog.Logger
// 注意："秘书"是"主簿"的备选中文名称
func (A *T匝普日志) New奎沱秘书(msg说明 string) *slog.Logger {
	return A.Get奎沱日志(msg说明)
}
