package channel

import (
	"github.com/wild-work3/ww3-protocol/errkind"
	"github.com/wild-work3/ww3-protocol/jsonl"
)

// Raw 是协议裸 JSON。
type Raw = jsonl.RawMessage

// Err 是协议错误对象。
type Err = jsonl.ErrObj

// errf 构造协议错误。
func errf(kind errkind.Kind, scope errkind.Scope, format string, a ...any) *Err {
	return jsonl.Errorf(kind, scope, format, a...)
}
