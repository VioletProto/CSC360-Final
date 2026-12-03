package game

import (
	"errors"

	"github.com/VioletProto/CSC360-Final/internal/combat"
	"github.com/VioletProto/CSC360-Final/internal/equipment"
)

type Player struct {
	*combat.Fighter
	Potions int
}

func NewPlayer(name string) *Player {
	return &Player{
		Fighter: combat.NewFighter(combat.NewStats(name, 50, 3), equipment.NewSword(), combat.Melee{}),
		Potions: 2,
	}
}

func (p *Player) DrinkPotion() error {
	if p.Potions == 0 {
		return errors.New("no potions left")
	}

	p.Potions--
	p.Heal(15)
	return nil
}
