package phase

// PreMovePhaseHandler は技の効果が出る前の処理（行動の失敗・PP消費・技の成功判定・命中判定等）を行う。
// Registry に登録された手順を先頭から順に実行し、いずれかが Stop を返した時点で打ち切る。
type PreMovePhaseHandler struct {
	registry *Registry
}

func NewPreMovePhaseHandler(r *Registry) *PreMovePhaseHandler {
	return &PreMovePhaseHandler{registry: r}
}

// Handle は手順を順に実行する。
// 打ち切られた場合は PhaseEnd を、全手順を通過した場合は PhaseMoveResolve と ctx.Spec を返す。
func (pre *PreMovePhaseHandler) Handle(ctx PreMoveContext) Result {
	var messages []string
	for _, s := range pre.registry.preMoveSteps {
		r := s.Step(&ctx)
		messages = append(messages, r.Messages...)
		if r.Err != nil {
			return Result{Messages: messages, Err: r.Err}
		}
		if r.Stop {
			return Result{Messages: messages, NextPhase: PhaseEnd}
		}
	}
	return Result{Messages: messages, NextPhase: PhaseMoveResolve, ResolveSpec: ctx.Spec}
}
