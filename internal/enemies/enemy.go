package enemies

import (
	"github.com/VioletProto/CSC360-Final/internal/combat"
	"github.com/VioletProto/CSC360-Final/internal/equipment"
)

type Enemy interface {
	combat.Target
	Attack(target combat.Target) combat.AttackResult
	Taunt() string
}

type Goblin struct{ *combat.Fighter }

func NewGoblin() *Goblin {
	return &Goblin{combat.NewFighter(
		combat.NewStats("Goblin", 30, 1),
		equipment.NewBasic("Rusty Dagger", 6),
		combat.Melee{},
	)}
}

func (g *Goblin) Taunt() string { return "Shiny sword! Give it!" }

type Skeleton struct{ *combat.Fighter }

func NewSkeleton() *Skeleton {
	return &Skeleton{combat.NewFighter(
		combat.NewStats("Skeleton", 40, 8),
		equipment.NewBasic("Bone Club", 8),
		combat.Melee{},
	)}
}

func (s Skeleton) Taunt() string { return "*rattles menacingly" }
