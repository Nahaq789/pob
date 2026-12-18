package premove

import (
	"pob/battle/internal/domain/phase"
)

var _ phase.PreMoveStep = (*SkyDropSkip)(nil)

// SkyDropSkip はフリーフォールで行動順を飛ばされたかを判定する。
// wiki 技の成功判定 1
// 未実装: 何もせず通過する。
type SkyDropSkip struct{}

func NewSkyDropSkip() *SkyDropSkip { return &SkyDropSkip{} }

func (s *SkyDropSkip) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.StepResult{}
}
