package actionfailure

import (
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/status"
	"pob/battle/internal/domain/status/other"
)

var _ phase.PreMoveStep = (*MoveDisableFailure)(nil)

// MoveDisableFailure は使う技がかなしばりで封じられていれば Stop を返す。
// 封じられた技は選択時にも選べないが、選択後に同じターンでかなしばりを受けた場合にここで止まる。
// wiki 技の成功判定 3-8
type MoveDisableFailure struct{}

func NewMoveDisableFailure() *MoveDisableFailure { return &MoveDisableFailure{} }

func (m *MoveDisableFailure) Step(ctx *phase.PreMoveContext) phase.StepResult {
	activeP := ctx.Battle.PlayerById(ctx.ActorId).Active()
	var ms []string
	om := activeP.Status().OtherMap()

	if md, ok := om[status.OtherCondition(status.MoveDisabled)].(other.PreMoveChecker); ok {
		if msg, blocked := md.Handle(ctx.MoveId, activeP.Status().Others()); blocked {
			ms = append(ms, msg)
			return phase.StepResult{Messages: ms, Stop: true}
		}
	}
	return phase.StepResult{}
}
