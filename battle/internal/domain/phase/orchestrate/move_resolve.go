package orchestrate

import (
	"pob/battle/internal/domain/phase"
)

type MoveResolveOrchestrator struct {
	preMove     *phase.PreMovePhaseHandler
	moveResolve *phase.MoveResolvePhaseHandler
	postMove    *phase.PostMovePhaseHandler
}

func NewMoveResolveOrchestrator(pre *phase.PreMovePhaseHandler, m *phase.MoveResolvePhaseHandler, post *phase.PostMovePhaseHandler) *MoveResolveOrchestrator {
	return &MoveResolveOrchestrator{
		preMove:     pre,
		moveResolve: m,
		postMove:    post,
	}
}
