package rank

type Kind int

const (
	KindAttack Kind = iota
	KindDefence
	KindSpAttack
	KindSpDefence
	KindSpeed
	KindAccuracy
	KindEvasion
)
