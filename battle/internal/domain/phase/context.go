package phase

import (
	"pob/battle/internal/domain/battle"
	"pob/battle/internal/domain/damage"
	"pob/battle/internal/domain/pokemon"
)

type EntryContext struct {
	ActorId   string
	AbilityId int
	ItemId    int
	Battle    *battle.Battle
}

func NewEntryContext(actorId string, abilityId, itemId int, battle *battle.Battle) EntryContext {
	return EntryContext{
		ActorId:   actorId,
		AbilityId: abilityId,
		ItemId:    itemId,
		Battle:    battle,
	}
}

type ExitContext struct {
	ActorId   string
	AbilityId int
	ItemId    int
	Incoming  *pokemon.Pokemon
	Battle    *battle.Battle
}

func NewExitContext(actorId string, abilityId, itemId int, incoming *pokemon.Pokemon, battle *battle.Battle) ExitContext {
	return ExitContext{
		ActorId:   actorId,
		AbilityId: abilityId,
		ItemId:    itemId,
		Incoming:  incoming,
		Battle:    battle,
	}
}

// PreMoveContext は pre_move フェーズの各手順で共有するコンテキスト。
// 手順にはポインタで渡され、前の手順の結果（Spec 等）を後の手順に引き継ぐ。
type PreMoveContext struct {
	ActorId string
	MoveId  int
	Battle  *battle.Battle
	Spec    *damage.Spec // 技の仕様。手順の中で作成・書き換えし（タイプ変更等）、move_resolve に渡す
}

func NewPreMoveContext(actorId string, moveId int, battle *battle.Battle) PreMoveContext {
	return PreMoveContext{
		ActorId: actorId,
		MoveId:  moveId,
		Battle:  battle,
	}
}

type MoveResolveContext struct {
	damage.Spec
	Battle *battle.Battle
	IsCrit bool // CritHandler が解決後に設定。スナイパー等の後続ハンドラーが参照する
}

type PostMoveContext struct {
	Battle      *battle.Battle
	ActorId     string
	DefenderId  string
	DealtDamage int
}

func NewPostMoveContext(battle *battle.Battle, actorId, defenderId string, dealtDamage int) PostMoveContext {
	return PostMoveContext{
		Battle:      battle,
		ActorId:     actorId,
		DefenderId:  defenderId,
		DealtDamage: dealtDamage,
	}
}
