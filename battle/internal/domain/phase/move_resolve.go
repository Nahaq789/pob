package phase

import (
	"math/rand/v2"
	"pob/battle/internal/domain/damage"
	"pob/battle/internal/domain/move"
	"pob/battle/internal/domain/pokemon"
)

type MoveResolvePhaseHandler struct {
	registry *Registry
}

func NewMoveResolvePhaseHandler(r *Registry) *MoveResolvePhaseHandler {
	return &MoveResolvePhaseHandler{registry: r}
}

func (d *MoveResolvePhaseHandler) Handle(ctx MoveResolveContext) Result {
	actor := ctx.Battle.PlayerById(ctx.ActorId)
	attacker := actor.Active()
	defender := ctx.Battle.Opponent(actor).Active()

	// 混乱時の処理
	// 自傷は物理扱いで「自分の攻撃 vs 自分の防御」。急所判定はなく、ランク補正はそのまま乗る。
	if ctx.TargetSelf {
		random := 85 + rand.IntN(16)
		input := damage.NewDamageInput(damage.NewPower(ctx.Power), attacker.AttackStat(), attacker.DefenseStat(), random)
		dmg := input.CalcDamage()
		attacker.TakeDamage(dmg)

		return Result{
			Messages:  []string{"わけもわからず自分を攻撃した"},
			NextPhase: PhasePostMove,
		}
	}

	var messages []string

	moveHandler, hasMoveHandler := d.registry.resolveMoveHandlers[ctx.MoveId]

	if ctx.Category != move.DamageClassStatus {
		hitCount := 1
		if hasMoveHandler {
			hitCount = moveHandler.HitCount()
		}

		for range hitCount {
			// 固定ダメージ技は急所判定を行わないため、分岐前にリセットして前の発の結果を持ち越さない。
			ctx.IsCrit = false

			var dmg int
			if f, ok := moveHandler.(FixedDamager); ok {
				dmg = f.FixedDamage(ctx)
			} else {
				dmg = d.calcDamage(&ctx, attacker, defender, moveHandler)
			}
			defender.TakeDamage(dmg)

			// 被ダメージ時発動（じきゅうりょく・きのみ等）
			if abilityId := int(defender.Ability().GetCurrentId()); abilityId != 0 {
				if h, ok := d.registry.onHit.ability[abilityId]; ok {
					messages = append(messages, h.OnHit(ctx).Messages...)
				}
			}
			if item := defender.HeldItem(); item != nil {
				if h, ok := d.registry.onHit.item[int(item.Id())]; ok {
					messages = append(messages, h.OnHit(ctx).Messages...)
				}
			}
		}
	}

	// 追加効果計算
	if hasMoveHandler {
		messages = append(messages, moveHandler.AfterEffect(ctx).Messages...)
	}

	return Result{
		Messages:  messages,
		NextPhase: PhasePostMove,
	}
}

// calcDamage は各ハンドラーの補正値を Merge し、ダメージ計算式で 1 発分のダメージを返す。
// 能力値の補正（StatMod）は攻撃・防御の実数値に適用してから計算式に渡す。
// ctx.IsCrit は後続の被弾時ハンドラーも参照するため、ポインタで受け取り更新する。
// 攻撃・防御の実数値は急所の確定後に決める（急所時はランクの一部を無視するため）。
func (d *MoveResolvePhaseHandler) calcDamage(ctx *MoveResolveContext, attacker, defender *pokemon.Pokemon, moveHandler MoveHandler) int {
	random := 85 + rand.IntN(16)

	var mod damage.DamageMod
	var statMod damage.StatMod // 能力値の補正（すなあらし・こだわりハチマキ等）

	// 基本ハンドラーを順に実行。CritHandler が先頭に登録されている前提で、
	// mod.Crit が確定した時点で ctx.IsCrit を更新し後続ハンドラーが参照できるようにする。
	for _, h := range d.registry.resolveBaseHandlers {
		mod = damage.Merge(mod, h.Mod(*ctx))
		if mod.Crit != nil && mod.Crit.Value > 1.0 {
			ctx.IsCrit = true
		}
	}
	for _, h := range d.registry.statModBaseHandlers {
		statMod = damage.MergeStat(statMod, h.StatMod(*ctx))
	}

	// 攻撃側の特性・道具（スナイパー・いのちのたま・ちからもち・こだわりハチマキ等）
	if abilityId := int(attacker.Ability().GetCurrentId()); abilityId != 0 {
		if h, ok := d.registry.resolve.attacker.ability[abilityId]; ok {
			mod = damage.Merge(mod, h.Mod(*ctx))
		}
		if h, ok := d.registry.statMod.attacker.ability[abilityId]; ok {
			statMod = damage.MergeStat(statMod, h.StatMod(*ctx))
		}
	}
	if item := attacker.HeldItem(); item != nil {
		if h, ok := d.registry.resolve.attacker.item[int(item.Id())]; ok {
			mod = damage.Merge(mod, h.Mod(*ctx))
		}
		if h, ok := d.registry.statMod.attacker.item[int(item.Id())]; ok {
			statMod = damage.MergeStat(statMod, h.StatMod(*ctx))
		}
	}

	// 防御側の特性・道具（マルチスケイル・フィルター・もふもふ・ふしぎなうろこ・とつげきチョッキ等）
	if abilityId := int(defender.Ability().GetCurrentId()); abilityId != 0 {
		if h, ok := d.registry.resolve.defender.ability[abilityId]; ok {
			mod = damage.Merge(mod, h.Mod(*ctx))
		}
		if h, ok := d.registry.statMod.defender.ability[abilityId]; ok {
			statMod = damage.MergeStat(statMod, h.StatMod(*ctx))
		}
	}
	if item := defender.HeldItem(); item != nil {
		if h, ok := d.registry.resolve.defender.item[int(item.Id())]; ok {
			mod = damage.Merge(mod, h.Mod(*ctx))
		}
		if h, ok := d.registry.statMod.defender.item[int(item.Id())]; ok {
			statMod = damage.MergeStat(statMod, h.StatMod(*ctx))
		}
	}
	if moveHandler != nil {
		mod = damage.Merge(mod, moveHandler.Mod(*ctx))
	}

	attack, def := battleStats(attacker, defender, ctx.Category, ctx.IsCrit)
	attack, def = statMod.Apply(attack, def)
	input := damage.NewDamageInput(damage.NewPower(ctx.Power), attack, def, random, mod.ToOptions()...)
	return input.CalcDamage()
}

// battleStats は技の分類に応じた攻撃側の攻撃（特攻）と防御側の防御（特防）を返す。
// 急所時は攻撃側の下がったランク・防御側の上がったランクを無視する。
func battleStats(attacker, defender *pokemon.Pokemon, category move.DamageClass, isCrit bool) (attack, def int) {
	switch {
	case category == move.DamageClassPhysical && isCrit:
		return attacker.CritAttackStat(), defender.CritDefenseStat()
	case category == move.DamageClassPhysical:
		return attacker.AttackStat(), defender.DefenseStat()
	case isCrit:
		return attacker.CritSpAttackStat(), defender.CritSpDefenseStat()
	default:
		return attacker.SpAttackStat(), defender.SpDefenseStat()
	}
}
