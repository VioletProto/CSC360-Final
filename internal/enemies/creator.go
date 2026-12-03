package enemies

type Creator interface {
	CreateEnemy() Enemy
}

type GoblinCamp struct{}

func (GoblinCamp) CreateEnemy() Enemy { return NewGoblin() }

type Crypt struct{}

func (Crypt) CreateEnemy() Enemy { return NewSkeleton() }
