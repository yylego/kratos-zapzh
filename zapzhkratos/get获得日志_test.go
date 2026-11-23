package zapzhkratos

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestT匝普日志_Get奎沱主簿(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	v匝普日志 := New匝普日志(zaplog.NewZap(zap.New(core)), New日志配置())

	applog := v匝普日志.Get奎沱主簿("测试用例")

	applog.Info("woca", "k1", "[a]", "k2", "[b]")
	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, "woca", entries[0].Message)
	require.Equal(t, map[string]any{"caption": "测试用例", "k1": "[a]", "k2": "[b]"}, entries[0].ContextMap())
}

func TestT匝普日志_New奎沱秘书(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	v匝普日志 := New匝普日志(zaplog.NewZap(zap.New(core)), New日志配置())

	applog := v匝普日志.New奎沱秘书("测试秘书")

	applog.Info("我爱 Luo Luo", "我爱", "Luo Luo")
	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, "我爱 Luo Luo", entries[0].Message)
	require.Equal(t, map[string]any{"caption": "测试秘书", "我爱": "Luo Luo"}, entries[0].ContextMap())
}
