package student

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUpdateJSON checks the FieldMask format used in HTTP requests.
// TestUpdateJSON 验证 HTTP 请求中的字段掩码格式。
func TestUpdateJSON(t *testing.T) {
	const body = `{"className":"A","updateMask":"className,age"}`
	var req UpdateStudentRequest
	require.NoError(t, json.Unmarshal([]byte(body), &req))
	require.Equal(t, []string{"class_name", "age"}, req.GetUpdateMask().GetPaths())
	data, err := json.Marshal(&req)
	require.NoError(t, err)
	require.JSONEq(t, body, string(data))
}
