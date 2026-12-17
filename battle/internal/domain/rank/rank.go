package rank

import (
	"fmt"
	"math/rand/v2"
)

type Rank struct {
	attack, defence, spAttack, spDefence, speed, accuracy, evasion BasicRank
	critical                                                       CriticalRank
}

func NewRank() Rank {
	b := NewBasicRank()
	return Rank{
		attack:    b,
		defence:   b,
		spAttack:  b,
		spDefence: b,
		speed:     b,
		accuracy:  b,
		evasion:   b,
		critical:  NewCriticalRank(),
	}
}

func (r Rank) Attack() BasicRank      { return r.attack }
func (r Rank) Defence() BasicRank     { return r.defence }
func (r Rank) SpAttack() BasicRank    { return r.spAttack }
func (r Rank) SpDefence() BasicRank   { return r.spDefence }
func (r Rank) Speed() BasicRank       { return r.speed }
func (r Rank) Critical() CriticalRank { return r.critical }
func (r Rank) Accuracy() BasicRank    { return r.accuracy }
func (r Rank) Evasion() BasicRank     { return r.evasion }

// 自分の命中ランクと相手の回避ランクの差分から命中補正値を返す。
func (r Rank) AccuracyRank(oe BasicRank) (AccuracyRank, error) {
	a, err := NewAccuracyRank(r.accuracy.stage, oe.stage)
	if err != nil {
		return AccuracyRank{}, err
	}

	return a, nil
}

func (r Rank) RollCritical(moveCriticalStage int) (bool, error) {
	c, err := r.critical.Up(moveCriticalStage)
	if err != nil {
		return false, err
	}
	threshold := int(c.value * 10000)
	return rand.IntN(10000) < threshold, nil
}

func (r *Rank) basic(k Kind) (*BasicRank, error) {
	switch k {
	case KindAttack:
		return &r.attack, nil
	case KindDefence:
		return &r.defence, nil
	case KindSpAttack:
		return &r.spAttack, nil
	case KindSpDefence:
		return &r.spDefence, nil
	case KindSpeed:
		return &r.speed, nil
	case KindAccuracy:
		return &r.accuracy, nil
	case KindEvasion:
		return &r.evasion, nil
	default:
		return nil, fmt.Errorf("unexpected rank kind: %d", k)
	}
}

func (r Rank) Change(k Kind, stage int) (Rank, int, string, error) {
	b, err := r.basic(k)
	if err != nil {
		return r, 0, "", err
	}
	var basic BasicRank
	var msg string
	before := b.Stage()
	if stage > 0 {
		basic, msg, err = b.Up(stage)
		if err != nil {
			return r, 0, msg, err
		}
	} else {
		basic, msg, err = b.Down(stage)
		if err != nil {
			return r, 0, msg, err
		}
	}
	*b = basic
	after := b.Stage()
	return r, (after - before), msg, nil
}
