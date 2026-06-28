package zapzhkratos

import (
	"testing"

	"github.com/yylego/zaplog"
)

func TestT匝普日志_Get奎沱主簿(t *testing.T) {
	v匝普日志 := New匝普日志(zaplog.LOGGER, New日志配置())

	applog := v匝普日志.Get奎沱主簿("测试用例")

	applog.Info("woca", "k1", "[a]", "k2", "[b]")
}

func TestT匝普日志_New奎沱秘书(t *testing.T) {
	v匝普日志 := New匝普日志(zaplog.LOGGER, New日志配置())

	applog := v匝普日志.New奎沱秘书("测试秘书")

	applog.Info("我爱 Luo Luo", "我爱", "Luo Luo")
}
