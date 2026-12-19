package article

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUpdateJSON checks the FieldMask format used in HTTP requests.
// TestUpdateJSON 验证 HTTP 请求中的字段掩码格式。
func TestUpdateJSON(t *testing.T) {
	const body = `{"studentId":"2","updateMask":"studentId,content"}`
	var req UpdateArticleRequest
	require.NoError(t, json.Unmarshal([]byte(body), &req))
	require.Equal(t, []string{"student_id", "content"}, req.GetUpdateMask().GetPaths())
	data, err := json.Marshal(&req)
	require.NoError(t, err)
	require.JSONEq(t, body, string(data))
}
