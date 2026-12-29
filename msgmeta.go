package main

import "encoding/json"

// MsgMeta is a map[string]any that implements json.Marshaler/json.Unmarshaler,
// for the ChatMessage.Meta field (mllm, see ../mostly/mllm/xt.go).
// Persisted in the db via gorm's serializer:json column.
//
// Known keys: "filename" (path; message should be refreshed with file
// contents every round), "ephemeral" (int; default 0 meaning none,
// >0 means truncate the contents of this message after N messages,
// counted after the message was replied to).
type MsgMeta map[string]any

var _ json.Marshaler = MsgMeta{}
var _ json.Unmarshaler = (*MsgMeta)(nil)

// MarshalJSON implements [json.Marshaler]
func (m MsgMeta) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any(m))
}

// UnmarshalJSON implements [json.Unmarshaler]
func (m *MsgMeta) UnmarshalJSON(b []byte) error {
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*m = v
	return nil
}
