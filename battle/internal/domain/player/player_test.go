package player_test

import (
	"errors"
	"testing"

	"pob/battle/internal/domain/ability"
	"pob/battle/internal/domain/apperror"
	"pob/battle/internal/domain/hp"
	"pob/battle/internal/domain/move"
	"pob/battle/internal/domain/nature"
	"pob/battle/internal/domain/player"
	"pob/battle/internal/domain/pokemon"
	"pob/battle/internal/domain/pp"
	"pob/battle/internal/domain/ptype"
	"pob/battle/internal/domain/rank"
	"pob/battle/internal/domain/status"
	"pob/battle/internal/domain/status/other/rule"
	"pob/battle/internal/domain/vo"
)

// newSelectMovePokemon は技 ID が 1 から始まり、現在 PP が pps の順に並ぶポケモンを返す。
func newSelectMovePokemon(pps []int, others ...status.OtherStatus) *pokemon.Pokemon {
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

// newSelectMovePlayer は active を場に出した（選出まで完了した）プレイヤーを返す。
func newSelectMovePlayer(t *testing.T, active *pokemon.Pokemon) *player.Player {
	t.Helper()
	p := player.NewPlayer("p1", "Player1", [6]*pokemon.Pokemon{
		active, newSelectMovePokemon([]int{10}), newSelectMovePokemon([]int{10}),
	}, nil)
	if err := p.Select([3]int{0, 1, 2}); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlayer_SelectMove(t *testing.T) {
	tests := []struct {
		name    string
		pps     []int
		others  []status.OtherStatus
		moveId  int
		wantErr bool
	}{
		{"PP のある技: 選択できる", []int{10, 10}, nil, 2, false},
		{"設定していない技: ErrMoveNotSelectable", []int{10, 10}, nil, 3, true},
		{"PP 切れの技: ErrMoveNotSelectable", []int{10, 0}, nil, 2, true},
		{"かなしばりで封じられた技: ErrMoveNotSelectable", []int{10, 10}, []status.OtherStatus{rule.NewMoveDisabled(4, 2)}, 2, true},
		{"アンコール中にアンコールされた技: 選択できる", []int{10, 10}, []status.OtherStatus{rule.NewEncore(1)}, 1, false},
		{"アンコール中に別の技: ErrMoveNotSelectable", []int{10, 10}, []status.OtherStatus{rule.NewEncore(1)}, 2, true},
		{"全技 PP 切れでわるあがき: 選択できる", []int{0, 0}, nil, move.StruggleId, false},
		{"選べる技があるのにわるあがき: ErrMoveNotSelectable", []int{10, 10}, nil, move.StruggleId, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newSelectMovePlayer(t, newSelectMovePokemon(tt.pps, tt.others...))

			err := p.SelectMove(tt.moveId)

			if tt.wantErr {
				if !errors.Is(err, apperror.ErrMoveNotSelectable) {
					t.Errorf("expected ErrMoveNotSelectable, got %v", err)
				}
				if p.HasPendingMove() {
					t.Error("expected no pending move")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			req := p.PullPendingMove()
			if req == nil || req.MoveId != tt.moveId {
				t.Errorf("expected pending move %d, got %+v", tt.moveId, req)
			}
		})
	}
}
