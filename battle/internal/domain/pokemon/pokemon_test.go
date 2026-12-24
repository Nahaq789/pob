package pokemon_test

import (
	"slices"
	"testing"

	"pob/battle/internal/domain/ability"
	"pob/battle/internal/domain/hp"
	"pob/battle/internal/domain/move"
	"pob/battle/internal/domain/nature"
	"pob/battle/internal/domain/pokemon"
	"pob/battle/internal/domain/pp"
	"pob/battle/internal/domain/ptype"
	"pob/battle/internal/domain/rank"
	"pob/battle/internal/domain/status"
	"pob/battle/internal/domain/status/other/rule"
	"pob/battle/internal/domain/vo"
)

func newCritTestPokemon() *pokemon.Pokemon {
	a := ability.NewAbility(0, "")
	return pokemon.NewPokemon(
		1, "テスト", 0, "",
		[2]ptype.Type{ptype.Normal, ptype.Normal},
		pokemon.BaseStats{},
		pokemon.RealStats{Speed: 100},
		nature.Nature{},
		&a,
		[4]*move.Move{},
		hp.NewHP(100),
		rank.NewRank(),
		status.NewStatus(),
		nil, nil,
		false,
	)
}

func TestPokemon_CritStage(t *testing.T) {
	t.Run("NewRank で生成: stage=0", func(t *testing.T) {
		p := newCritTestPokemon()
		if got := p.CritStage(); got != 0 {
			t.Errorf("expected 0, got %d", got)
		}
	})
}

func TestPokemon_RollCritical(t *testing.T) {
	t.Run("bonus=3: 常に急所", func(t *testing.T) {
		p := newCritTestPokemon()
		for range 300 {
			crit, err := p.RollCritical(3)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !crit {
				t.Fatal("expected crit=true with bonus=3")
			}
		}
	})

	t.Run("bonus=0: true と false の両方が返る", func(t *testing.T) {
		p := newCritTestPokemon()
		gotTrue, gotFalse := false, false
		// 発生率 1/24 のため 300 試行では true が出ない可能性があり 3000 試行とする
		for range 3000 {
			crit, err := p.RollCritical(0)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if crit {
				gotTrue = true
			} else {
				gotFalse = true
			}
			if gotTrue && gotFalse {
				break
			}
		}
		if !gotTrue {
			t.Error("3000試行で急所（true）が一度も発生しなかった")
		}
		if !gotFalse {
			t.Error("3000試行で急所なし（false）が一度も発生しなかった")
		}
	})
}

func newHasTypeTestPokemon(types [2]ptype.Type) *pokemon.Pokemon {
	a := ability.NewAbility(0, "")
	return pokemon.NewPokemon(
		1, "テスト", 0, "",
		types,
		pokemon.BaseStats{},
		pokemon.RealStats{Speed: 100},
		nature.Nature{},
		&a,
		[4]*move.Move{},
		hp.NewHP(100),
		rank.NewRank(),
		status.NewStatus(),
		nil, nil,
		false,
	)
}

func TestPokemon_HasType(t *testing.T) {
	tests := []struct {
		name  string
		types [2]ptype.Type
		arg   ptype.Type
		want  bool
	}{
		{"単タイプで一致: true", [2]ptype.Type{ptype.Fire, ptype.None}, ptype.Fire, true},
		{"複合タイプの第1タイプと一致: true", [2]ptype.Type{ptype.Water, ptype.Ground}, ptype.Water, true},
		{"複合タイプの第2タイプと一致: true", [2]ptype.Type{ptype.Water, ptype.Ground}, ptype.Ground, true},
		{"不一致: false", [2]ptype.Type{ptype.Water, ptype.Ground}, ptype.Fire, false},
		// 単タイプの [1] は ptype.None だが、None は常に false を返す。
		{"単タイプに None を指定: false", [2]ptype.Type{ptype.Fire, ptype.None}, ptype.None, false},
		{"複合タイプに None を指定: false", [2]ptype.Type{ptype.Water, ptype.Ground}, ptype.None, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newHasTypeTestPokemon(tt.types)
			if got := p.HasType(tt.arg); got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func newRankTestPokemon() *pokemon.Pokemon {
	a := ability.NewAbility(0, "")
	return pokemon.NewPokemon(
		1, "テスト", 0, "",
		[2]ptype.Type{ptype.Normal, ptype.Normal},
		pokemon.BaseStats{},
		pokemon.RealStats{Attack: 100, Defense: 100, SpAttack: 100, SpDefense: 100, Speed: 100},
		nature.Nature{},
		&a,
		[4]*move.Move{},
		hp.NewHP(100),
		rank.NewRank(),
		status.NewStatus(),
		nil, nil,
		false,
	)
}

func TestPokemon_ChangeRank(t *testing.T) {
	t.Run("-2: AttackStat に反映される", func(t *testing.T) {
		p := newRankTestPokemon()
		if _, err := p.ChangeRank(rank.KindAttack, -2); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := p.AttackStat(); got != 50 {
			t.Errorf("expected 50, got %d", got)
		}
	})

	t.Run("-2: RankChange に Kind・Delta・Message が入る", func(t *testing.T) {
		p := newRankTestPokemon()
		got, err := p.ChangeRank(rank.KindAttack, -2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := pokemon.RankChange{Kind: rank.KindAttack, Delta: -2, Message: "が がくっとさがった"}
		if got != want {
			t.Errorf("expected %+v, got %+v", want, got)
		}
	})

	t.Run("連続で変化: 累積される", func(t *testing.T) {
		p := newRankTestPokemon()
		for range 2 {
			if _, err := p.ChangeRank(rank.KindDefence, 1); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if got := p.DefenseStat(); got != 200 {
			t.Errorf("expected 200, got %d", got)
		}
	})

	t.Run("未定義の Kind: エラー", func(t *testing.T) {
		p := newRankTestPokemon()
		if _, err := p.ChangeRank(rank.Kind(99), 1); err == nil {
			t.Error("expected error, got nil")
		}
	})
}

func TestPokemon_CritStat(t *testing.T) {
	tests := []struct {
		name  string
		kind  rank.Kind
		stage int
		stat  func(*pokemon.Pokemon) int
		want  int
	}{
		{"CritAttackStat 下降: ランク無視", rank.KindAttack, -2, (*pokemon.Pokemon).CritAttackStat, 100},
		{"CritAttackStat 変化なし: 実数値", rank.KindAttack, 0, (*pokemon.Pokemon).CritAttackStat, 100},
		{"CritAttackStat 上昇: ランク反映", rank.KindAttack, 2, (*pokemon.Pokemon).CritAttackStat, 200},
		{"CritSpAttackStat 下降: ランク無視", rank.KindSpAttack, -2, (*pokemon.Pokemon).CritSpAttackStat, 100},
		{"CritSpAttackStat 変化なし: 実数値", rank.KindSpAttack, 0, (*pokemon.Pokemon).CritSpAttackStat, 100},
		{"CritSpAttackStat 上昇: ランク反映", rank.KindSpAttack, 2, (*pokemon.Pokemon).CritSpAttackStat, 200},
		{"CritDefenseStat 下降: ランク反映", rank.KindDefence, -2, (*pokemon.Pokemon).CritDefenseStat, 50},
		{"CritDefenseStat 変化なし: 実数値", rank.KindDefence, 0, (*pokemon.Pokemon).CritDefenseStat, 100},
		{"CritDefenseStat 上昇: ランク無視", rank.KindDefence, 2, (*pokemon.Pokemon).CritDefenseStat, 100},
		{"CritSpDefenseStat 下降: ランク反映", rank.KindSpDefence, -2, (*pokemon.Pokemon).CritSpDefenseStat, 50},
		{"CritSpDefenseStat 変化なし: 実数値", rank.KindSpDefence, 0, (*pokemon.Pokemon).CritSpDefenseStat, 100},
		{"CritSpDefenseStat 上昇: ランク無視", rank.KindSpDefence, 2, (*pokemon.Pokemon).CritSpDefenseStat, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newRankTestPokemon()
			if _, err := p.ChangeRank(tt.kind, tt.stage); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tt.stat(p); got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

// newSelectableTestPokemon は技 ID が 1 から始まり、現在 PP が pps の順に並ぶポケモンを返す。
func newSelectableTestPokemon(pps []int, others ...status.OtherStatus) *pokemon.Pokemon {
	a := ability.NewAbility(0, "")
	var moves [4]*move.Move
	for i, c := range pps {
		m := move.NewMove(i+1, pp.NewPP(vo.NewCount(c), 10), 0, 0, 0, move.DamageClassStatus, ptype.Normal)
		moves[i] = &m
	}
	return pokemon.NewPokemon(
		1, "テスト", 0, "",
		[2]ptype.Type{ptype.Normal, ptype.None},
		pokemon.BaseStats{},
		pokemon.RealStats{Speed: 100},
		nature.Nature{},
		&a,
		moves,
		hp.NewHP(100),
		rank.NewRank(),
		status.NewStatusWith(nil, others),
		nil, nil,
		false,
	)
}

func TestPokemon_SelectableMoveIds(t *testing.T) {
	struggle := []int{move.StruggleId}
	tests := []struct {
		name   string
		pps    []int
		others []status.OtherStatus
		want   []int
	}{
		{"制限なし: 全技", []int{10, 10, 10, 10}, nil, []int{1, 2, 3, 4}},
		{"技が4つ未満: 設定済みの技のみ", []int{10, 10}, nil, []int{1, 2}},
		{"PP 切れの技あり: その技を除く", []int{10, 0, 10, 10}, nil, []int{1, 3, 4}},
		{"全技 PP 切れ: わるあがきのみ", []int{0, 0, 0, 0}, nil, struggle},
		{"かなしばり: 封じられた技を除く", []int{10, 10, 10}, []status.OtherStatus{rule.NewMoveDisabled(4, 2)}, []int{1, 3}},
		{"かなしばりで残りの技が PP 切れ: わるあがきのみ", []int{0, 10}, []status.OtherStatus{rule.NewMoveDisabled(4, 2)}, struggle},
		{"アンコール: アンコールされた技のみ", []int{10, 10, 10, 10}, []status.OtherStatus{rule.NewEncore(3)}, []int{3}},
		{"アンコールされた技が PP 切れ: わるあがきのみ", []int{10, 0}, []status.OtherStatus{rule.NewEncore(2)}, struggle},
		{"アンコールと別の技のかなしばり: アンコールされた技のみ", []int{10, 10, 10}, []status.OtherStatus{rule.NewEncore(1), rule.NewMoveDisabled(4, 2)}, []int{1}},
		{"アンコールされた技がかなしばり: わるあがきのみ", []int{10, 10, 10}, []status.OtherStatus{rule.NewEncore(1), rule.NewMoveDisabled(4, 1)}, struggle},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newSelectableTestPokemon(tt.pps, tt.others...).SelectableMoveIds()
			if !slices.Equal(got, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestPokemon_MoveIdToUse(t *testing.T) {
	tests := []struct {
		name     string
		others   []status.OtherStatus
		selected int
		want     int
	}{
		{"状態変化なし: 選んだ技のまま", nil, 2, 2},
		{"アンコール中に別の技を選択: アンコールされた技に書き換え", []status.OtherStatus{rule.NewEncore(1)}, 2, 1},
		{"アンコール中にアンコールされた技を選択: そのまま", []status.OtherStatus{rule.NewEncore(1)}, 1, 1},
		{"アンコール中にわるあがきを選択: わるあがきのまま", []status.OtherStatus{rule.NewEncore(1)}, move.StruggleId, move.StruggleId},
		{"かなしばりのみ: 選んだ技のまま", []status.OtherStatus{rule.NewMoveDisabled(4, 2)}, 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newSelectableTestPokemon([]int{10, 10, 10}, tt.others...).MoveIdToUse(tt.selected)
			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}
