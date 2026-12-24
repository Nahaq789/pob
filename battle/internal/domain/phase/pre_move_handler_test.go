package phase_test

import (
	"errors"
	"testing"

	"pob/battle/internal/domain/damage"
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/status"
)

// preMoveFakeStep は呼び出しを calls に記録し、固定の結果を返すテスト用の手順。
type preMoveFakeStep struct {
	name   string
	calls  *[]string
	result phase.StepResult
	setup  func(ctx *phase.PreMoveContext)
}

func (s *preMoveFakeStep) Step(ctx *phase.PreMoveContext) phase.StepResult {
	*s.calls = append(*s.calls, s.name)
	if s.setup != nil {
		s.setup(ctx)
	}
	return s.result
}

func newPreMoveFakeHandler(steps ...phase.PreMoveStep) *phase.PreMovePhaseHandler {
	r := phase.NewRegistry()
	for _, s := range steps {
		r.AddPreMoveStep(s)
	}
	return phase.NewPreMovePhaseHandler(r)
}

// newPreMoveFakeContext は Handle が場のポケモンを参照できるよう、バトルを入れたコンテキストを返す。
func newPreMoveFakeContext() phase.PreMoveContext {
	b, actorId := newPreMoveBattle(newPreMovePokemon("テスト", status.NewStatus(), 1))
	return phase.PreMoveContext{Battle: b, ActorId: actorId, MoveId: 1}
}

func TestPreMovePhaseHandler_Handle(t *testing.T) {
	t.Run("手順なし: PhaseMoveResolve", func(t *testing.T) {
		result := newPreMoveFakeHandler().Handle(newPreMoveFakeContext())
		if result.NextPhase != phase.PhaseMoveResolve {
			t.Errorf("expected PhaseMoveResolve, got %v", result.NextPhase)
		}
	})

	t.Run("全手順を通過: 登録順に実行される", func(t *testing.T) {
		var calls []string
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "a", calls: &calls},
			&preMoveFakeStep{name: "b", calls: &calls},
			&preMoveFakeStep{name: "c", calls: &calls},
		)
		h.Handle(newPreMoveFakeContext())
		if len(calls) != 3 || calls[0] != "a" || calls[1] != "b" || calls[2] != "c" {
			t.Errorf("expected [a b c], got %v", calls)
		}
	})

	t.Run("全手順を通過: 各手順のメッセージが順に集まる", func(t *testing.T) {
		var calls []string
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "a", calls: &calls, result: phase.StepResult{Messages: []string{"m1"}}},
			&preMoveFakeStep{name: "b", calls: &calls, result: phase.StepResult{Messages: []string{"m2", "m3"}}},
		)
		result := h.Handle(newPreMoveFakeContext())
		if len(result.Messages) != 3 || result.Messages[0] != "m1" || result.Messages[2] != "m3" {
			t.Errorf("expected [m1 m2 m3], got %v", result.Messages)
		}
	})

	t.Run("手順で設定した Spec: 後の手順と ResolveSpec に引き継がれる", func(t *testing.T) {
		var calls []string
		var seen *damage.Spec
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "build", calls: &calls, setup: func(ctx *phase.PreMoveContext) {
				ctx.Spec = &damage.Spec{Power: 90}
			}},
			&preMoveFakeStep{name: "read", calls: &calls, setup: func(ctx *phase.PreMoveContext) {
				seen = ctx.Spec
			}},
		)
		result := h.Handle(newPreMoveFakeContext())
		if seen == nil || seen.Power != 90 {
			t.Errorf("expected later step to see Spec{Power: 90}, got %+v", seen)
		}
		if result.ResolveSpec == nil || result.ResolveSpec.Power != 90 {
			t.Errorf("expected ResolveSpec{Power: 90}, got %+v", result.ResolveSpec)
		}
	})

	t.Run("Stop: PhaseEnd", func(t *testing.T) {
		var calls []string
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "stop", calls: &calls, result: phase.StepResult{Stop: true}},
		)
		result := h.Handle(newPreMoveFakeContext())
		if result.NextPhase != phase.PhaseEnd {
			t.Errorf("expected PhaseEnd, got %v", result.NextPhase)
		}
	})

	t.Run("Stop: 以降の手順は実行されない", func(t *testing.T) {
		var calls []string
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "a", calls: &calls},
			&preMoveFakeStep{name: "stop", calls: &calls, result: phase.StepResult{Stop: true}},
			&preMoveFakeStep{name: "after", calls: &calls},
		)
		h.Handle(newPreMoveFakeContext())
		if len(calls) != 2 || calls[1] != "stop" {
			t.Errorf("expected [a stop], got %v", calls)
		}
	})

	t.Run("Stop: それまでのメッセージと Stop した手順のメッセージが返る", func(t *testing.T) {
		var calls []string
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "a", calls: &calls, result: phase.StepResult{Messages: []string{"m1"}}},
			&preMoveFakeStep{name: "stop", calls: &calls, result: phase.StepResult{Messages: []string{"m2"}, Stop: true}},
		)
		result := h.Handle(newPreMoveFakeContext())
		if len(result.Messages) != 2 || result.Messages[0] != "m1" || result.Messages[1] != "m2" {
			t.Errorf("expected [m1 m2], got %v", result.Messages)
		}
	})

	t.Run("Err: Err が返り以降の手順は実行されない", func(t *testing.T) {
		var calls []string
		wantErr := errors.New("boom")
		h := newPreMoveFakeHandler(
			&preMoveFakeStep{name: "err", calls: &calls, result: phase.StepResult{Err: wantErr}},
			&preMoveFakeStep{name: "after", calls: &calls},
		)
		result := h.Handle(newPreMoveFakeContext())
		if !errors.Is(result.Err, wantErr) {
			t.Errorf("expected %v, got %v", wantErr, result.Err)
		}
		if len(calls) != 1 {
			t.Errorf("expected [err], got %v", calls)
		}
	})
}

func TestRunSteps(t *testing.T) {
	t.Run("全手順を通過: Stop=false", func(t *testing.T) {
		var calls []string
		r := phase.RunSteps(&phase.PreMoveContext{}, []phase.PreMoveStep{
			&preMoveFakeStep{name: "a", calls: &calls},
			&preMoveFakeStep{name: "b", calls: &calls},
		})
		if r.Stop {
			t.Error("expected Stop=false")
		}
	})

	t.Run("全手順を通過: メッセージが順に集まる", func(t *testing.T) {
		var calls []string
		r := phase.RunSteps(&phase.PreMoveContext{}, []phase.PreMoveStep{
			&preMoveFakeStep{name: "a", calls: &calls, result: phase.StepResult{Messages: []string{"m1"}}},
			&preMoveFakeStep{name: "b", calls: &calls, result: phase.StepResult{Messages: []string{"m2"}}},
		})
		if len(r.Messages) != 2 || r.Messages[0] != "m1" || r.Messages[1] != "m2" {
			t.Errorf("expected [m1 m2], got %v", r.Messages)
		}
	})

	t.Run("Stop: Stop=true で以降の手順は実行されない", func(t *testing.T) {
		var calls []string
		r := phase.RunSteps(&phase.PreMoveContext{}, []phase.PreMoveStep{
			&preMoveFakeStep{name: "stop", calls: &calls, result: phase.StepResult{Messages: []string{"m1"}, Stop: true}},
			&preMoveFakeStep{name: "after", calls: &calls},
		})
		if !r.Stop {
			t.Error("expected Stop=true")
		}
		if len(calls) != 1 {
			t.Errorf("expected [stop], got %v", calls)
		}
		if len(r.Messages) != 1 || r.Messages[0] != "m1" {
			t.Errorf("expected [m1], got %v", r.Messages)
		}
	})

	t.Run("Err: Err が返り以降の手順は実行されない", func(t *testing.T) {
		var calls []string
		wantErr := errors.New("boom")
		r := phase.RunSteps(&phase.PreMoveContext{}, []phase.PreMoveStep{
			&preMoveFakeStep{name: "err", calls: &calls, result: phase.StepResult{Err: wantErr}},
			&preMoveFakeStep{name: "after", calls: &calls},
		})
		if !errors.Is(r.Err, wantErr) {
			t.Errorf("expected %v, got %v", wantErr, r.Err)
		}
		if len(calls) != 1 {
			t.Errorf("expected [err], got %v", calls)
		}
	})

	t.Run("入れ子: 中の手順の Stop で外のループも止まる", func(t *testing.T) {
		var calls []string
		inner := &preMoveNestedStep{steps: []phase.PreMoveStep{
			&preMoveFakeStep{name: "inner-stop", calls: &calls, result: phase.StepResult{Stop: true}},
		}}
		r := phase.RunSteps(&phase.PreMoveContext{}, []phase.PreMoveStep{
			inner,
			&preMoveFakeStep{name: "after", calls: &calls},
		})
		if !r.Stop {
			t.Error("expected Stop=true")
		}
		if len(calls) != 1 || calls[0] != "inner-stop" {
			t.Errorf("expected [inner-stop], got %v", calls)
		}
	})
}

// preMoveNestedStep は中に手順のリストを持つ手順（行動の失敗等）を模したテスト用の手順。
type preMoveNestedStep struct {
	steps []phase.PreMoveStep
}

func (s *preMoveNestedStep) Step(ctx *phase.PreMoveContext) phase.StepResult {
	return phase.RunSteps(ctx, s.steps)
}
