package premove

import (
	"pob/battle/internal/domain/damage"
	"pob/battle/internal/domain/move"
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/ptype"
	"pob/battle/internal/domain/status"
	statusother "pob/battle/internal/domain/status/other"
)

// Legacy は枠組みへの移行前の pre_move の処理を、そのまま1つの手順にまとめた暫定の手順。
// wiki「技の成功判定」の項目ごとの手順に分割したら削除する。
//
// 含まれる処理: 3 行動の失敗（ねむり/こおり・ひるみ・アンコール・かなしばり・こんらん・まひ）、Spec の作成。
// こんらんの自傷は移行前と同じく TargetSelf の Spec を作って move_resolve に流す（本来は pre_move で完結させる）。
type Legacy struct{}

func NewLegacy() *Legacy { return &Legacy{} }

func (l *Legacy) Step(ctx *phase.PreMoveContext) phase.StepResult {
	activeP := ctx.Battle.PlayerById(ctx.ActorId).Active()
	var messages []string

	// 状態異常判定
	main := activeP.Status().Main()
	if main != nil {
		switch main.Condition() {
		case status.Sleep:
			activeP.DecrementMainStatusCount()
			message, ok := main.IsSleep(activeP.Name())
			messages = append(messages, message)
			if ok {
				return phase.StepResult{Messages: messages, Stop: true}
			}
		case status.Freeze:
			activeP.DecrementMainStatusCount()
			message, ok := main.IsFreeze(activeP.Name())
			messages = append(messages, message)
			if ok {
				return phase.StepResult{Messages: messages, Stop: true}
			}
		default:
		}
	}

	otherMap := activeP.Status().OtherMap()

	// ひるみ判定
	if fl, ok := otherMap[status.OtherCondition(status.Flinch)].(statusother.Flincher); ok {
		messages = append(messages, fl.Handle(activeP.Name()))
		return phase.StepResult{Messages: messages, Stop: true}
	}

	// アンコール判定
	if enc, ok := otherMap[status.OtherCondition(status.Encore)].(statusother.PreMoveChecker); ok {
		if message, blocked := enc.Handle(ctx.MoveId, activeP.Status().Others()); blocked {
			messages = append(messages, message)
			return phase.StepResult{Messages: messages, Stop: true}
		}
	}

	// かなしばり判定
	if md, ok := otherMap[status.OtherCondition(status.MoveDisabled)].(statusother.PreMoveChecker); ok {
		if message, blocked := md.Handle(ctx.MoveId, activeP.Status().Others()); blocked {
			messages = append(messages, message)
			return phase.StepResult{Messages: messages, Stop: true}
		}
	}

	// 混乱判定
	if confuseStatus, ok := otherMap[status.OtherCondition(status.Confusion)]; ok {
		cleared, _, message := confuseStatus.Resolve(status.OtherStatusContext{ActorName: activeP.Name()})
		if cleared {
			activeP.RemoveOtherStatus(status.OtherCondition(status.Confusion))
			if message != "" {
				messages = append(messages, message)
			}
		}
		if !cleared {
			if selfHitter, ok := confuseStatus.(statusother.SelfHitter); ok {
				if msg, hit := selfHitter.CheckSelfHit(activeP.Name()); hit {
					messages = append(messages, msg)
					ctx.Spec = &damage.Spec{
						ActorId:    ctx.ActorId,
						Type:       ptype.None,
						Power:      40,
						Category:   move.DamageClassPhysical,
						MustHit:    true,
						CanCrit:    false,
						TargetSelf: true,
					}
					return phase.StepResult{Messages: messages}
				}
			}
		}
	}

	// まひ状態であれば、このタイミングで麻痺の判定をおこなう
	if main != nil && main.IsParalysis() {
		if message, p := main.CheckParalysis(activeP.Name()); p {
			messages = append(messages, message)
			return phase.StepResult{Messages: messages, Stop: true}
		}
	}

	m, err := activeP.MoveById(ctx.MoveId)
	if err != nil {
		return phase.StepResult{Messages: messages, Err: err}
	}
	ctx.Spec = &damage.Spec{
		ActorId:  ctx.ActorId,
		MoveId:   ctx.MoveId,
		Type:     m.Type(),
		Power:    m.Power(),
		Category: m.DamageClass(),
		MustHit:  m.Accuracy() == 0,
		CanCrit:  true,
		// TODO: Move に急所ランク補正(PokeAPI meta.crit_rate)を追加後に設定
		CritBonus: 0,
	}
	return phase.StepResult{Messages: messages}
}
