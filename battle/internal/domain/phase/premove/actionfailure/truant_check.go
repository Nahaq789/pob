package actionfailure

import "pob/battle/internal/domain/phase"

var _ phase.PreMoveStep = (*TruantCheck)(nil)

// TruantCheck はなまけのカウントを消費し、怠けるターンであれば Stop を返す。
// 技の反動で動けないとき（3-1 で止まったとき）もカウントは消費する。
// wiki 技の成功判定 3-4
// 未実装: 何もせず通過する。
type TruantCheck struct{}

func NewTruantCheck() *TruantCheck { return &TruantCheck{} }

func (t *TruantCheck) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.StepResult{}
}
