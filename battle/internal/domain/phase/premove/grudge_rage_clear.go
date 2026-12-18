package premove

import "pob/battle/internal/domain/phase"

var _ phase.PreMoveStep = (*GrudgeRageClear)(nil)

// GrudgeRageClear は行動時に自身のおんねん・いかり状態を解除する。判定ではないため常に通過する。
// wiki 技の成功判定 2
// 未実装: 何もせず通過する。
type GrudgeRageClear struct{}

func NewGrudgeRageClear() *GrudgeRageClear { return &GrudgeRageClear{} }

func (g *GrudgeRageClear) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.StepResult{}
}
