package actionfailure

import "pob/battle/internal/domain/phase"

var _ phase.PreMoveStep = (*FocusPunchFailure)(nil)

// FocusPunchFailure はきあいパンチを使うとき、そのターンにすでにダメージを受けていれば Stop を返す。
// ダイマックスポケモンは対象外（本プロジェクトではダイマックスを扱わない）。
// wiki 技の成功判定 3-5
// 未実装: 何もせず通過する。
type FocusPunchFailure struct{}

func NewFocusPunchFailure() *FocusPunchFailure { return &FocusPunchFailure{} }

func (f *FocusPunchFailure) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.StepResult{}
}
