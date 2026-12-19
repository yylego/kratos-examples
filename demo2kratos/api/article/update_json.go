package article

import "google.golang.org/protobuf/encoding/protojson"

// MarshalJSON keeps the FieldMask string format in application/json requests.
// MarshalJSON 在普通 JSON 请求中也用字符串表示字段掩码。
func (req *UpdateArticleRequest) MarshalJSON() ([]byte, error) {
	return protojson.Marshal(req)
}

// UnmarshalJSON accepts both update_mask and updateMask with the same path syntax.
// UnmarshalJSON 识别 update_mask 和 updateMask，字段路径均按 Protobuf JSON 规范解析。
func (req *UpdateArticleRequest) UnmarshalJSON(data []byte) error {
	return protojson.Unmarshal(data, req)
}
