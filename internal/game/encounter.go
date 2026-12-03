package game

import (
	"github.com/VioletProto/CSC360-Final/internal/combat"
	"github.com/VioletProto/CSC360-Final/internal/enemies"
)

type Encounter struct {
	Player *Player
	Enemy  enemies.Enemy
}

func Setup(p *Player, c enemies.Creator) *Encounter {
	return &Encounter{Player: p, Enemy: c.CreateEnemy()}
}

func (e *Encounter) PlayerTurn(style combat.AttackStrategy) combat.AttackResult {
	e.Player.SetStrategy(style)
	return e.Player.Attack(e.Enemy)
}

func (e *Encounter) EnemyTurn() combat.AttackResult {
	return e.Enemy.Attack(e.Player)
}

func (e *Encounter) Over() (bool, string) {
	switch {
	case !e.Enemy.IsAlive():
		return true, e.Player.Name() + " wins!"
	case !e.Player.IsAlive():
		return true, e.Enemy.Name() + " wins!"
	}
	return false, ""
}
