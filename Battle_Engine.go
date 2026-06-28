package main

import "fmt"

type Pokemon struct {
	Name string
	HP int
	Attack int
}

func attack(attacker Pokemon, defender *Pokemon) {
	fmt.Printf("%s has attacked %s! \n", attacker.Name, defender.Name)
	
	defender.HP -= attacker.Attack

	fmt.Printf("%s has %d HP! \n", defender.Name, defender.HP)
}

func main() {
	
	Player := Pokemon{}
	Enemy := Pokemon{}
	
	// Player
	fmt.Print("Enter Your Pokemon Name:-")
	fmt.Scanln(&Player.Name)

	fmt.Print("Enter Your Pokemon HP:-")
	fmt.Scanln(&Player.HP)

	fmt.Print("Enter Your Pokemon Attack:-")
	fmt.Scanln(&Player.Attack)

	// Enemy
	fmt.Print("\nEnter Enemy Pokemon Name:-")
	fmt.Scanln(&Enemy.Name)

	fmt.Print("Enter Enemy Pokemon HP:-")
	fmt.Scanln(&Enemy.HP)

	fmt.Print("Enter Enemy Pokemon Attack:-")
	fmt.Scanln(&Enemy.Attack)

	fmt.Println("\n\n\n---Battle Started---\n\n\n")

	for Player.HP >= 0 && Enemy.HP >= 0{

    attack(Player, &Enemy)
		
		if Enemy.HP <= 0 {
        fmt.Println(Player.Name, "wins!")
        break
    }

    attack(Enemy, &Player)

    if Player.HP <= 0 {
        fmt.Println(Enemy.Name, "wins!")
        break
    }

	}
	
}
