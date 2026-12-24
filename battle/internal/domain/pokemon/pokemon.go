package pokemon

import (
	"pob/battle/internal/domain/ability"
	"pob/battle/internal/domain/apperror"
	"pob/battle/internal/domain/hp"
	"pob/battle/internal/domain/item"
	"pob/battle/internal/domain/move"
	"pob/battle/internal/domain/nature"
	"pob/battle/internal/domain/ptype"
	"pob/battle/internal/domain/rank"
	"pob/battle/internal/domain/status"
	"pob/battle/internal/domain/status/other"
)

type PokemonId int

// 種族値を管理する専用パッケージ実装後に差し替え予定。
type BaseStats struct {
	HP, Attack, Defense, SpAttack, SpDefense, Speed int
}

// pkg/stats（実数値計算）と対応する専用パッケージ実装後に差し替え予定。
type RealStats struct {
	HP, Attack, Defense, SpAttack, SpDefense, Speed int
}

type RankChange struct {
	Kind    rank.Kind
	Delta   int
	Message string
}

// Pokemon はバトル中の1体のポケモンを表す集約。
// フィールドが多いため、値のコピーを避けるためポインタレシーバーで統一する。
type Pokemon struct {
	// 固定データ
	id        PokemonId
	name      string
	slot      int
	nickname  string
	types     [2]ptype.Type
	baseStats BaseStats
	realStats RealStats
	nature    nature.Nature
	ability   *ability.Ability
	moves     [4]*move.Move

	// 動的データ
	currentHP        hp.HP
	rank             rank.Rank
	status           status.Status
	heldItem         *item.Item
	lastConsumedItem *item.Item
	lastUsedMoveId   int
	// このターンに場に出たばかりかフラグ
	justEntered bool
	events      []DomainEvent
}

// NewPokemon はPokemonのコンストラクタ。
// box-serviceから集約された全データを一括で受け取る想定のため、
// 部分的な省略を許容しないフルコンストラクタとする。
func NewPokemon(
	id PokemonId,
	name string,
	slot int,
	nickname string,
	types [2]ptype.Type,
	baseStats BaseStats,
	realStats RealStats,
	nature nature.Nature,
	ability *ability.Ability,
	moves [4]*move.Move,
	currentHP hp.HP,
	rank rank.Rank,
	st status.Status,
	heldItem *item.Item,
	lastConsumedItem *item.Item,
	justEntered bool,
) *Pokemon {
	return &Pokemon{
		id:               id,
		name:             name,
		slot:             slot,
		nickname:         nickname,
		types:            types,
		baseStats:        baseStats,
		realStats:        realStats,
		nature:           nature,
		ability:          ability,
		moves:            moves,
		currentHP:        currentHP,
		rank:             rank,
		status:           st,
		heldItem:         heldItem,
		lastConsumedItem: lastConsumedItem,
		justEntered:      justEntered,
		events:           []DomainEvent{},
	}
}

// Entered はこのポケモンが場に出た直後の状態遷移をまとめる。
// 現状はjustEnteredのセットのみ。将来的に場に出た時の他の状態変化があればここに追加。
func (p *Pokemon) Entered() {
	p.justEntered = true
}

func (p *Pokemon) Exited() {
	p.justEntered = false
}

func (p *Pokemon) IsFainted() bool {
	return p.currentHP.IsEmpty()
}

func (p *Pokemon) ResetOnSwitchOut() {
}

// 素早さの実数値
func (p *Pokemon) Speed() int {
	s := float64(p.realStats.Speed) * p.rank.Speed().Value()
	// 状態異常がまひの場合は素早さが1/4になる
	if m := p.status.Main(); m != nil && m.Condition() == status.Paralysis {
		s *= 0.25
	}
	return int(s)
}

func (p *Pokemon) Id() PokemonId { return p.id }

func (p *Pokemon) Name() string { return p.name }

// func (p *Pokemon) Slot() int { return p.slot }
//
// func (p *Pokemon) Nickname() string { return p.nickname }
//
// Types はポケモンのタイプを返す。単タイプの場合は [1] が ptype.None になる。
func (p *Pokemon) Types() [2]ptype.Type { return p.types }

// func (p *Pokemon) BaseStats() BaseStats { return p.baseStats }
//
// func (p *Pokemon) RealStats() RealStats { return p.realStats }
//
// func (p *Pokemon) Nature() Nature { return p.nature }
func (p *Pokemon) Ability() *ability.Ability { return p.ability }

func (p *Pokemon) Moves() [4]*move.Move { return p.moves }
func (p *Pokemon) MoveById(moveId int) (*move.Move, error) {
	for _, m := range p.moves {
		if m == nil {
			continue
		}
		if m.Id() == moveId {
			return m, nil
		}
	}
	return nil, apperror.ErrMoveNotFound
}

// func (p *Pokemon) CurrentHP() vo.Count { return p.currentHP }
func (p *Pokemon) Rank() rank.Rank { return p.rank }

// func (p *Pokemon) MainStatus() status.MainStatus { return p.mainStatus }
//
// func (p *Pokemon) OtherStatuses() []statusother.OtherStatus { return p.otherStatuses }
func (p *Pokemon) Status() status.Status { return p.status }
func (p *Pokemon) HeldItem() *item.Item  { return p.heldItem }

//
// func (p *Pokemon) LastConsumedItem() *item.Item { return p.lastConsumedItem }

// SetJustEntered は場に出た直後（初手選出・交代成立時）に呼び出す。
func (p *Pokemon) SetJustEntered() {
	p.justEntered = true
}

// ClearJustEntered はターン終了時（フェーズ6）に呼び出し、フラグを解除する。
func (p *Pokemon) ClearJustEntered() {
	p.justEntered = false
}

// IsJustEntered は場に出たばかりかどうかを返す。
func (p *Pokemon) IsJustEntered() bool {
	return p.justEntered
}

// LastUsedMoveId は最後に使った技（PP を消費した技）の ID を返す。アンコール・かなしばり等が参照する。
func (p *Pokemon) LastUsedMoveId() int { return p.lastUsedMoveId }

// SetLastUsedMoveId は最後に使った技を記録する。PP を消費したタイミングで呼ぶ。
func (p *Pokemon) SetLastUsedMoveId(moveId int) {
	p.lastUsedMoveId = moveId
}

func (p *Pokemon) RemoveOtherStatus(kind status.OtherCondition) {
	p.status.RemoveOtherStatus(kind)
}

func (p *Pokemon) AttackStat() int {
	return int(float64(p.realStats.Attack) * p.rank.Attack().Value())
}

// CritAttackStat は急所時の攻撃の実数値を返す。下がったランクは無視し、上がったランクは反映する。
func (p *Pokemon) CritAttackStat() int {
	r := p.rank.Attack().Stage()
	if r < 0 {
		return p.realStats.Attack
	}
	return int(float64(p.realStats.Attack) * p.rank.Attack().Value())
}

func (p *Pokemon) SpAttackStat() int {
	return int(float64(p.realStats.SpAttack) * p.rank.SpAttack().Value())
}

// CritSpAttackStat は急所時の特攻の実数値を返す。下がったランクは無視し、上がったランクは反映する。
func (p *Pokemon) CritSpAttackStat() int {
	r := p.rank.SpAttack().Stage()
	if r < 0 {
		return p.realStats.SpAttack
	}
	return int(float64(p.realStats.SpAttack) * p.rank.SpAttack().Value())
}

func (p *Pokemon) DefenseStat() int {
	return int(float64(p.realStats.Defense) * p.rank.Defence().Value())
}

// CritDefenseStat は急所時の防御の実数値を返す。上がったランクは無視し、下がったランクは反映する。
func (p *Pokemon) CritDefenseStat() int {
	r := p.rank.Defence().Stage()
	if r > 0 {
		return p.realStats.Defense
	}
	return int(float64(p.realStats.Defense) * p.rank.Defence().Value())
}

func (p *Pokemon) SpDefenseStat() int {
	return int(float64(p.realStats.SpDefense) * p.rank.SpDefence().Value())
}

// CritSpDefenseStat は急所時の特防の実数値を返す。上がったランクは無視し、下がったランクは反映する。
func (p *Pokemon) CritSpDefenseStat() int {
	r := p.rank.SpDefence().Stage()
	if r > 0 {
		return p.realStats.SpDefense
	}
	return int(float64(p.realStats.SpDefense) * p.rank.SpDefence().Value())
}

// CritStage は現在の急所ランクを返す。
func (p *Pokemon) CritStage() int { return p.rank.Critical().Stage() }

// RollCritical は急所ランクに技の急所補正 bonus を加算して急所判定を行う。
func (p *Pokemon) RollCritical(bonus int) (bool, error) {
	return p.rank.RollCritical(bonus)
}

func (p *Pokemon) TakeDamage(amount int) {
	p.currentHP = p.currentHP.Damage(amount)
}

// DecrementMainStatusCount はメインの状態異常のカウントを1減らす。
// ねむりターン経過など、ターン消費を伴う状態異常の更新に使用する。
func (p *Pokemon) DecrementMainStatusCount() {
	if p.status.Main() == nil {
		return
	}
	nm := p.status.Main().DecrementCount()
	if nm.Count().IsEmpty() {
		p.status.ForceSetMainStatus(nil)
		return
	}
	p.status.ForceSetMainStatus(&nm)
}

// ClearMainStatus はメインの状態異常を解除する。
func (p *Pokemon) ClearMainStatus() {
	p.status.ForceSetMainStatus(nil)
}

// HasType はポケモンが指定タイプを持つかを返す。
// ptype.None は常に false を返す（タイプなしの技はタイプ一致にならず、単タイプの [1] とも一致させないため）。
func (p *Pokemon) HasType(t ptype.Type) bool {
	return t != ptype.None && (p.types[0] == t || p.types[1] == t)
}

func (p *Pokemon) ChangeRank(k rank.Kind, stage int) (RankChange, error) {
	nr, delta, msg, err := p.rank.Change(k, stage)
	if err != nil {
		return RankChange{}, err
	}
	p.rank = nr
	return RankChange{Kind: k, Delta: delta, Message: msg}, nil
}

// SelectableMoveIds は選択可能な技 ID を返す。
// PP 切れの技と、状態変化（かなしばり・アンコール等）で選べない技を除く。
func (p *Pokemon) SelectableMoveIds() []int {
	var ids []int
	for _, m := range p.moves {
		if m == nil || m.PP().IsEmpty() || !p.allowsMove(m.Id()) {
			continue
		}
		ids = append(ids, m.Id())
	}
	if len(ids) == 0 {
		// 使用可能な技が存在しない場合、わるあがきを返す
		return []int{move.StruggleId}
	}
	return ids
}

// allowsMove は状態変化がその技の選択を許すかを返す。
func (p *Pokemon) allowsMove(moveId int) bool {
	for _, o := range p.status.Others() {
		if b, ok := o.(other.MoveBlocker); ok && b.BlocksMoveId(moveId) {
			return false
		}
		if f, ok := o.(other.MoveForcer); ok && f.ForcesMoveId() != moveId {
			return false
		}
	}
	return true
}

// MoveIdToUse は選んだ技 selected の代わりに実際に使う技 ID を返す。
// 技を選んだあと同じターンにアンコール等を受けた場合は、強制された技に書き換える。
// わるあがきは強制された技が使えないときに選ぶため、書き換えない。
func (p *Pokemon) MoveIdToUse(selected int) int {
	if selected == move.StruggleId {
		return selected
	}
	for _, o := range p.status.Others() {
		if f, ok := o.(other.MoveForcer); ok {
			return f.ForcesMoveId()
		}
	}
	return selected
}
