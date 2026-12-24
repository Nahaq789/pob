package rule

import (
	"fmt"
	"pob/battle/internal/domain/status"
	"pob/battle/internal/domain/vo"
)

// MoveDisabled はかなしばり状態を管理する。
// 直前に使用した技を指定ターン数の間使用不能にする状態異常。
// remaining が 0 になると Resolve が cleared=true を返し、状態が解除される。
// 封じた技は選択時に Pokemon.SelectableMoveIds が BlocksMoveId で除き、選択後に受けた場合は Handle（3-8）で止める。
type MoveDisabled struct {
	kind      status.ClearedOverTurns
	remaining vo.Count
	moveId    int
}

func NewMoveDisabled(turns int, moveId int) *MoveDisabled {
	return &MoveDisabled{
		kind:      status.MoveDisabled,
		remaining: vo.NewCount(turns),
		moveId:    moveId,
	}
}

func (m *MoveDisabled) Resolve(ctx status.OtherStatusContext) (bool, bool, string) {
	m.remaining = m.remaining.Decrement()
	if m.remaining.IsEmpty() {
		return true, false, fmt.Sprintf("%sへのかなしばりが解除された", ctx.ActorName)
	}
	return false, false, ""
}

func (m *MoveDisabled) Kind() status.OtherCondition {
	return status.OtherCondition(m.kind)
}

func (m *MoveDisabled) MoveId() int { return m.moveId }

func (m *MoveDisabled) BlocksMoveId(moveId int) bool { return m.moveId == moveId }

// Handle は selectedMoveId が封じた技なら、メッセージと blocked=true を返す（wiki 技の成功判定 3-8）。
// アンコールとの組み合わせは、選択時（Pokemon.SelectableMoveIds）と行動時の書き換え（Pokemon.MoveIdToUse）で済んでいるため見ない。
func (m *MoveDisabled) Handle(selectedMoveId int, _ []status.OtherStatus) (string, bool) {
	if selectedMoveId == m.moveId {
		return "かなしばりで技が出せない", true
	}
	return "", false
}
