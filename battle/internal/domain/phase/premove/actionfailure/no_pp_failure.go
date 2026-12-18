package actionfailure

import "pob/battle/internal/domain/phase"

var _ phase.PreMoveStep = (*NoPPFailure)(nil)

// NoPPFailure は技の PP が残っていなければ Stop を返す。
// 技の選択時にも PP 0 の技は選べないが、選択後に PP が減った場合（先に動いた相手のうらみ等）にここで止まる。
// wiki 技の成功判定 3-3
type NoPPFailure struct{}

func NewNoPPFailure() *NoPPFailure { return &NoPPFailure{} }

func (n *NoPPFailure) Step(ctx *phase.PreMoveContext) phase.StepResult {
	activeP := ctx.Battle.PlayerById(ctx.ActorId).Active()
	move, err := activeP.MoveById(ctx.MoveId)
	if err != nil {
		return phase.StepResult{Err: err}
	}
	if move.PP().IsEmpty() {
		return phase.StepResult{
			Messages: []string{"しかし技のポイントがなかった！"},
			Stop:     true,
		}
	}
	return phase.StepResult{}
}
