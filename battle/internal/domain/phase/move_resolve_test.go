package phase_test

import (
	"testing"

	"pob/battle/internal/domain/ability"
	"pob/battle/internal/domain/battle"
	"pob/battle/internal/domain/damage"
	"pob/battle/internal/domain/hp"
	"pob/battle/internal/domain/move"
	"pob/battle/internal/domain/nature"
	"pob/battle/internal/domain/phase"
	"pob/battle/internal/domain/player"
	"pob/battle/internal/domain/pokemon"
	"pob/battle/internal/domain/ptype"
	"pob/battle/internal/domain/rank"
	"pob/battle/internal/domain/status"
)

// ── helpers ───────────────────────────────────────────────────────────────────

// moveResolveAlwaysCrit は常に急所補正を返すテスト用の基本ハンドラー。
type moveResolveAlwaysCrit struct{}

func (moveResolveAlwaysCrit) Mod(ctx phase.MoveResolveContext) damage.DamageMod {
	return damage.DamageMod{Crit: damage.Override(1.5)}
}

// newMoveResolvePokemon は全能力の実数値が 100 のポケモンを生成する。
// HP の残量を外から参照できないため、ダメージ量は maxHP を閾値にした IsFainted で判定する。
func newMoveResolvePokemon(name string, maxHP int, realStats pokemon.RealStats) *pokemon.Pokemon {
	a := ability.NewAbility(0, "")
	return pokemon.NewPokemon(
		1, name, 0, "",
		[2]ptype.Type{ptype.Normal, ptype.Normal},
		pokemon.BaseStats{},
		realStats,
		nature.Nature{},
		&a,
		[4]*move.Move{},
		hp.NewHP(maxHP),
		rank.NewRank(),
		status.NewStatus(),
		nil, nil,
		false,
	)
}

func newMoveResolveStats() pokemon.RealStats {
	return pokemon.RealStats{Attack: 100, Defense: 100, SpAttack: 100, SpDefense: 100, Speed: 100}
}

// newMoveResolveBattle は attacker を "actor"、defender を "opp" のアクティブとしてバトルを構築する。
func newMoveResolveBattle(attacker, defender *pokemon.Pokemon) *battle.Battle {
	stats := newMoveResolveStats()
	p1 := player.NewPlayer("actor", "Player1", [6]*pokemon.Pokemon{
		attacker,
		newMoveResolvePokemon("ダミー1", 100, stats),
		newMoveResolvePokemon("ダミー2", 100, stats),
	}, nil)
	p2 := player.NewPlayer("opp", "Player2", [6]*pokemon.Pokemon{
		defender,
		newMoveResolvePokemon("あいて2", 100, stats),
		newMoveResolvePokemon("あいて3", 100, stats),
	}, nil)
	if err := p1.Select([3]int{0, 1, 2}); err != nil {
		panic(err)
	}
	if err := p2.Select([3]int{0, 1, 2}); err != nil {
		panic(err)
	}
	return battle.NewBattle(p1, p2)
}

func newMoveResolveContext(b *battle.Battle, power int, category move.DamageClass, targetSelf bool) phase.MoveResolveContext {
	return phase.MoveResolveContext{
		Spec: damage.Spec{
			ActorId:    "actor",
			MoveId:     1,
			Type:       ptype.Normal,
			Power:      power,
			Category:   category,
			CanCrit:    !targetSelf,
			TargetSelf: targetSelf,
		},
		Battle: b,
	}
}

func newMoveResolveRegistry(crit bool) *phase.Registry {
	r := phase.NewRegistry()
	if crit {
		r.AddResolveBase(moveResolveAlwaysCrit{})
	}
	return r
}

// ── tests ─────────────────────────────────────────────────────────────────────

// 威力 100・実数値 100 同士の場合のダメージ（乱数 85〜100）:
//
//	攻撃/防御 1倍・急所       : 46×1.5=69 → 58〜69
//	攻撃 0.5倍 or 防御 2倍・急所: 24×1.5=36 → 30〜36
//	攻撃 2倍 or 防御 0.5倍・急所: 90×1.5=135 → 114〜135
//	攻撃 0.5倍・急所なし       : 24 → 20〜24
//	攻撃 1倍・急所なし         : 46 → 39〜46
//
// 防御側の HP を 2 つの範囲の間に置き、IsFainted でどちらの計算になったかを判定する。
func TestMoveResolvePhaseHandler_Handle_CritRank(t *testing.T) {
	tests := []struct {
		name          string
		category      move.DamageClass
		crit          bool
		attackerKind  rank.Kind
		attackerStage int
		defenderKind  rank.Kind
		defenderStage int
		defenderHP    int
		wantFainted   bool
	}{
		{"物理・急所・攻撃側の下降ランク: 無視される", move.DamageClassPhysical, true, rank.KindAttack, -2, rank.KindDefence, 0, 50, true},
		{"物理・急所・攻撃側の上昇ランク: 反映される", move.DamageClassPhysical, true, rank.KindAttack, 2, rank.KindDefence, 0, 100, true},
		{"物理・急所・防御側の上昇ランク: 無視される", move.DamageClassPhysical, true, rank.KindAttack, 0, rank.KindDefence, 2, 50, true},
		{"物理・急所・防御側の下降ランク: 反映される", move.DamageClassPhysical, true, rank.KindAttack, 0, rank.KindDefence, -2, 100, true},
		{"物理・急所なし・攻撃側の下降ランク: 反映される", move.DamageClassPhysical, false, rank.KindAttack, -2, rank.KindDefence, 0, 30, false},
		{"特殊・急所・攻撃側の下降ランク: 無視される", move.DamageClassSpecial, true, rank.KindSpAttack, -2, rank.KindSpDefence, 0, 50, true},
		{"特殊・急所・防御側の上昇ランク: 無視される", move.DamageClassSpecial, true, rank.KindSpAttack, 0, rank.KindSpDefence, 2, 50, true},
		{"特殊・急所なし・攻撃側の下降ランク: 反映される", move.DamageClassSpecial, false, rank.KindSpAttack, -2, rank.KindSpDefence, 0, 30, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attacker := newMoveResolvePokemon("こうげき", 100, newMoveResolveStats())
			defender := newMoveResolvePokemon("ぼうぎょ", tt.defenderHP, newMoveResolveStats())
			if _, err := attacker.ChangeRank(tt.attackerKind, tt.attackerStage); err != nil {
				t.Fatal(err)
			}
			if _, err := defender.ChangeRank(tt.defenderKind, tt.defenderStage); err != nil {
				t.Fatal(err)
			}
			b := newMoveResolveBattle(attacker, defender)
			h := phase.NewMoveResolvePhaseHandler(newMoveResolveRegistry(tt.crit))

			h.Handle(newMoveResolveContext(b, 100, tt.category, false))

			if got := defender.IsFainted(); got != tt.wantFainted {
				t.Errorf("expected fainted=%v, got %v", tt.wantFainted, got)
			}
		})
	}
}

// 自傷は威力 40・物理。自分の実数値 100 同士の場合: 19 → 16〜19。
func TestMoveResolvePhaseHandler_Handle_SelfHit(t *testing.T) {
	t.Run("相手の防御が高い: 自分の防御で計算される", func(t *testing.T) {
		// 相手の防御 400 で計算されると 6 → 5〜6 となり HP 10 は残る。
		attacker := newMoveResolvePokemon("こうげき", 10, newMoveResolveStats())
		oppStats := newMoveResolveStats()
		oppStats.Defense = 400
		defender := newMoveResolvePokemon("ぼうぎょ", 100, oppStats)
		b := newMoveResolveBattle(attacker, defender)
		h := phase.NewMoveResolvePhaseHandler(newMoveResolveRegistry(false))

		h.Handle(newMoveResolveContext(b, 40, move.DamageClassPhysical, true))

		if !attacker.IsFainted() {
			t.Error("expected attacker fainted (self-hit should use own defense)")
		}
	})

	t.Run("自分の攻撃ランク上昇: 反映される", func(t *testing.T) {
		// 攻撃 2倍: 37 → 31〜37。反映されなければ 16〜19 で HP 25 は残る。
		attacker := newMoveResolvePokemon("こうげき", 25, newMoveResolveStats())
		if _, err := attacker.ChangeRank(rank.KindAttack, 2); err != nil {
			t.Fatal(err)
		}
		defender := newMoveResolvePokemon("ぼうぎょ", 100, newMoveResolveStats())
		b := newMoveResolveBattle(attacker, defender)
		h := phase.NewMoveResolvePhaseHandler(newMoveResolveRegistry(false))

		h.Handle(newMoveResolveContext(b, 40, move.DamageClassPhysical, true))

		if !attacker.IsFainted() {
			t.Error("expected attacker fainted (attack rank should apply)")
		}
	})

	t.Run("急所ハンドラー登録あり: 急所補正がかからない", func(t *testing.T) {
		// 急所だと 28 → 24〜28 となり HP 20 は倒れる。
		attacker := newMoveResolvePokemon("こうげき", 20, newMoveResolveStats())
		defender := newMoveResolvePokemon("ぼうぎょ", 100, newMoveResolveStats())
		b := newMoveResolveBattle(attacker, defender)
		h := phase.NewMoveResolvePhaseHandler(newMoveResolveRegistry(true))

		h.Handle(newMoveResolveContext(b, 40, move.DamageClassPhysical, true))

		if attacker.IsFainted() {
			t.Error("expected attacker not fainted (self-hit should not crit)")
		}
	})

	t.Run("自傷: 相手はダメージを受けない", func(t *testing.T) {
		attacker := newMoveResolvePokemon("こうげき", 100, newMoveResolveStats())
		defender := newMoveResolvePokemon("ぼうぎょ", 1, newMoveResolveStats())
		b := newMoveResolveBattle(attacker, defender)
		h := phase.NewMoveResolvePhaseHandler(newMoveResolveRegistry(false))

		h.Handle(newMoveResolveContext(b, 40, move.DamageClassPhysical, true))

		if defender.IsFainted() {
			t.Error("expected defender not fainted")
		}
	})

	t.Run("自傷: 自傷メッセージあり", func(t *testing.T) {
		attacker := newMoveResolvePokemon("こうげき", 100, newMoveResolveStats())
		defender := newMoveResolvePokemon("ぼうぎょ", 100, newMoveResolveStats())
		b := newMoveResolveBattle(attacker, defender)
		h := phase.NewMoveResolvePhaseHandler(newMoveResolveRegistry(false))

		result := h.Handle(newMoveResolveContext(b, 40, move.DamageClassPhysical, true))

		if !containsMsg(result.Messages, "自分を攻撃した") {
			t.Errorf("expected self-hit message, got %v", result.Messages)
		}
	})
}
