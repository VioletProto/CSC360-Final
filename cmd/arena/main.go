package main

import (
	"fmt"

	"github.com/VioletProto/CSC360-Final/internal/combat"
	"github.com/VioletProto/CSC360-Final/internal/enemies"
	"github.com/VioletProto/CSC360-Final/internal/equipment"
	"github.com/VioletProto/CSC360-Final/internal/game"
)

func main() {
	p := game.NewPlayer("Hero")
	p.Equip(equipment.Enchant(equipment.Sharpen(p.Weapon())))
	fmt.Println("Equipped:", p.Weapon().Description(), p.Weapon().Power())

	for _, c := range []enemies.Creator{enemies.GoblinCamp{}, enemies.Crypt{}} {
		enc := game.Setup(p, c)
		fmt.Printf("A %s appears! %q\n", enc.Enemy.Name(), enc.Enemy.Taunt())

		for {
			r := enc.PlayerTurn(combat.Magic{})
			fmt.Printf("%s uses %s on %s for %d\n", r.Attacker, r.Style, r.Defender, r.Damage)
			if over, msg := enc.Over(); over {
				fmt.Println(msg)
				break
			}
			r = enc.EnemyTurn()
			fmt.Printf("%s hits %s for %d\n", r.Attacker, r.Defender, r.Damage)
			if over, msg := enc.Over(); over {
				fmt.Println(msg)
				break
			}
		}
	}
}
