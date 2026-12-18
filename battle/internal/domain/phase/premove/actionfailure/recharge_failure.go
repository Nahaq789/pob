package actionfailure

import "pob/battle/internal/domain/phase"

var _ phase.PreMoveStep = (*RechargeFailure)(nil)

// RechargeFailure は技の反動（はかいこうせん等）で動けないかを判定する。
// フリーフォールで行動順を飛ばされたときもここで判定される。
// wiki 技の成功判定 3-1
// 未実装: 何もせず通過する。
type RechargeFailure struct{}

func NewRechargeFailure() *RechargeFailure { return &RechargeFailure{} }

func (r *RechargeFailure) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.StepResult{}
}
