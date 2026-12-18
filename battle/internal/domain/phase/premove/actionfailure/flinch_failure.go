package actionfailure

import (
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/status"
	"pob/battle/internal/domain/status/other"
)

var _ phase.PreMoveStep = (*FlinchFailure)(nil)

// FlinchFailure はひるみ状態であれば Stop を返す。
// ダイマックスポケモンは対象外（本プロジェクトではダイマックスを扱わない）。
// wiki 技の成功判定 3-6
type FlinchFailure struct{}

func NewFlinchFailure() *FlinchFailure { return &FlinchFailure{} }

func (f *FlinchFailure) Step(ctx *phase.PreMoveContext) phase.StepResult {
	activeP := ctx.Battle.PlayerById(ctx.ActorId).Active()
	var ms []string
	om := activeP.Status().OtherMap()
	if fl, ok := om[status.OtherCondition(status.Flinch)].(other.Flincher); ok {
		ms = append(ms, fl.Handle(activeP.Name()))
		return phase.StepResult{Messages: ms, Stop: true}
	}
	return phase.StepResult{}
}
