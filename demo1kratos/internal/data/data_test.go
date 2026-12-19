package data

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/kratos-examples/demo1kratos/internal/conf"
)

// TestNewDataInvalidDSN checks that a config parse error reaches the calling code without a panic
// TestNewDataInvalidDSN 检查配置解析错误正常返回，不触发 panic
func TestNewDataInvalidDSN(t *testing.T) {
	var result *Data
	var cleanup func()
	var err error
	require.NotPanics(t, func() {
		result, cleanup, err = NewData(&conf.Data{
			Database: &conf.Data_Database{
				Driver: "postgres",
				Source: "host='",
			},
		}, slog.New(slog.DiscardHandler))
	})
	require.Nil(t, result)
	require.Nil(t, cleanup)
	require.Error(t, err)
	require.Equal(t, "cannot parse `host='`: failed to parse as keyword/value (unterminated quoted string in connection info string)", err.Error())
}
