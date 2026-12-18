package premove

import "pob/battle/internal/domain/phase"

var _ phase.PreMoveStep = (*ActionFailure)(nil)

// ActionFailure は行動の失敗を判定する。3-1〜3-17 の細かい項目（actionfailure パッケージ）を
// checks の順に判定し、いずれかで行動できなければ Stop を返す。ここで止まった場合 PP は消費しない。
// wiki 技の成功判定 3
type ActionFailure struct {
	checks []phase.PreMoveStep
}

func NewActionFailure() *ActionFailure {
	return &ActionFailure{
		checks: []phase.PreMoveStep{},
	}
}

// Step は checks を先頭から順に実行する。
func (a *ActionFailure) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.RunSteps(ctx, a.checks)
}
