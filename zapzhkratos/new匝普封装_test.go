package zapzhkratos

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestNew创建匝普日志(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	v匝普日志 := New匝普日志(zaplog.NewZap(zap.New(core)), New日志配置())

	v模块匝普 := v匝普日志.Sub模块匝普()

	v模块匝普.LOG.Info("abc")
	v模块匝普.SUG.Info("xyz")
	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	for _, item := range entries {
		require.Equal(t, map[string]any{"模块位置": "new匝普封装_test.go"}, item.ContextMap())
	}
}

func TestNew创建匝普日志_With模块位置键名(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	v匝普日志 := New匝普日志(zaplog.NewZap(zap.New(core)), New日志配置().With模块位置键名("module"))

	v模块匝普 := v匝普日志.Sub模块匝普()

	v模块匝普.LOG.Info("abc")
	v模块匝普.SUG.Info("xyz")
	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	for _, item := range entries {
		require.Equal(t, map[string]any{"module": "new匝普封装_test.go"}, item.ContextMap())
	}
}
