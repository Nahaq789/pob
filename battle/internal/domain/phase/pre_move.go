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
	activeP := ctx.Battle.PlayerById(ctx.ActorId).Active()
	ctx.MoveId = activeP.MoveIdToUse(ctx.MoveId)
	r := RunSteps(&ctx, pre.registry.preMoveSteps)
	if r.Err != nil {
		return Result{Messages: r.Messages, Err: r.Err}
	}
	if r.Stop {
		return Result{Messages: r.Messages, NextPhase: PhaseEnd}
	}
	return Result{Messages: r.Messages, NextPhase: PhaseMoveResolve, ResolveSpec: ctx.Spec}
}

// RunSteps は steps を先頭から順に実行し、メッセージを集めて返す。
// いずれかの手順が Stop または Err を返した時点で打ち切り、その結果（それまでのメッセージを含む）を返す。
// 全手順を通過した場合は Stop=false で返す。
// フェーズ全体のループと、行動の失敗（wiki 3）のように中に手順を持つ手順の両方から使う。
func RunSteps(ctx *PreMoveContext, steps []PreMoveStep) StepResult {
	var messages []string
	for _, s := range steps {
		r := s.Step(ctx)
		messages = append(messages, r.Messages...)
		if r.Err != nil || r.Stop {
			return StepResult{Messages: messages, Stop: r.Stop, Err: r.Err}
		}
	}
	return StepResult{Messages: messages}
}
