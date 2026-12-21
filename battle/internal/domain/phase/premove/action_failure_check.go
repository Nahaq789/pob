package premove

import (
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/phase/premove/actionfailure"
)

var _ phase.PreMoveStep = (*ActionFailureCheck)(nil)

// ActionFailureCheck は行動の失敗を判定する。3-1〜3-17 の細かい項目（actionfailure パッケージ）を
// checks の順に判定し、いずれかで行動できなければ Stop を返す。ここで止まった場合 PP は消費しない。
// wiki 技の成功判定 3
type ActionFailureCheck struct {
	checks []phase.PreMoveStep
}

func NewActionFailureCheck() *ActionFailureCheck {
	return &ActionFailureCheck{
		checks: []phase.PreMoveStep{
			actionfailure.NewRechargeFailure(),
			actionfailure.NewSleepFreezeCheck(),
			actionfailure.NewNoPPFailure(),
			actionfailure.NewTruantCheck(),
			actionfailure.NewFocusPunchFailure(),
			actionfailure.NewFlinchFailure(),
			actionfailure.NewMoveDisableFailure(),
		},
	}
}

// Step は checks を先頭から順に実行する。
func (a *ActionFailureCheck) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.RunSteps(ctx, a.checks)
}
