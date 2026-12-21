package actionfailure

import (
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/status"
)

var _ phase.PreMoveStep = (*SleepFreezeCheck)(nil)

// SleepFreezeCheck はねむりのカウント消費・こおりの回復判定を行い、動けなければ Stop を返す。
// 目が覚めた・こおりが治った場合はそのまま行動できる。
// ねむり・こおりでも使える技（ねごと・いびき・かえんぐるま等）を使う場合も、カウント消費・回復判定は行う。
// wiki 技の成功判定 3-2
type SleepFreezeCheck struct{}

func NewSleepFreezeCheck() *SleepFreezeCheck { return &SleepFreezeCheck{} }

func (s *SleepFreezeCheck) Step(ctx *phase.PreMoveContext) phase.StepResult {
	activeP := ctx.Battle.PlayerById(ctx.ActorId).Active()
	var ms []string

	main := activeP.Status().Main()
	if main != nil {
		switch main.Condition() {
		case status.Sleep:
			activeP.DecrementMainStatusCount()
			// main は減らす前の値のままなので、減らした後の値で判定する
			m, ok := main.DecrementCount().IsSleep(activeP.Name())
			ms = append(ms, m)
			if ok {
				return phase.StepResult{Messages: ms, Stop: true}
			}
		case status.Freeze:
			m, ok := main.CheckFreeze(activeP.Name())
			ms = append(ms, m)
			if ok {
				return phase.StepResult{Messages: ms, Stop: true}
			}
			activeP.ClearMainStatus()
		}
	}
	return phase.StepResult{Messages: ms}
}
