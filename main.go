package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Fighter struct {
	name       string
	maxHP      int
	currentHP  int
	baseDamage int
	critChance int // у відсотках, 0–100
}

type BattleStats struct {
	totalRounds int
	playerWins  int
	enemyWins   int
	draws       int
	critHits    int
}

// створює бійців для одного раунду
func newFighters() (Fighter, Fighter) {
	defender := Fighter{
		name:       "Defender",
		maxHP:      110,
		currentHP:  110,
		baseDamage: 15,
		critChance: 25,
	}

	attacker := Fighter{
		name:       "Attacker",
		maxHP:      90,
		currentHP:  90,
		baseDamage: 18,
		critChance: 30,
	}

	return defender, attacker
}

// isAlive перевіряє, чи ще живий боєць
func isAlive(f Fighter) bool {
	return f.currentHP > 0
}

// attack виконує удар attacker по defender
func attack(attacker *Fighter, defender *Fighter) (int, bool) {
	roll := rand.Intn(100)

	damage := attacker.baseDamage
	crit := false

	// шанс крита
	if roll < attacker.critChance {
		damage *= 2
		crit = true
	}

	defender.currentHP -= damage
	if defender.currentHP < 0 {
		defender.currentHP = 0
	}

	return damage, crit
}

// simulateBattle моделює кілька раундів битви
func simulateBattle(rounds int) BattleStats {
	stats := BattleStats{}
	stats.totalRounds = rounds

	for r := 1; r <= rounds; r++ {
		fmt.Println("\n=== Round", r, "===")
		defender, attacker := newFighters()

		maxTurns := 10

		for turn := 0; turn < maxTurns; turn++ {
			fmt.Println("Turn", turn+1)

			// хід захисника
			dmg, crit := attack(&defender, &attacker)
			fmt.Println(defender.name, "hits", attacker.name, "for", dmg, "damage")
			if crit {
				stats.critHits++
			}

			if !isAlive(defender) || !isAlive(attacker) {
				break
			}

			// хід атакуючого
			dmg2, crit2 := attack(&attacker, &defender)
			fmt.Println(attacker.name, "hits", defender.name, "for", dmg2, "damage")
			if crit2 {
				stats.critHits++
			}

			if !isAlive(defender) || !isAlive(attacker) {
				break
			}
		}

		fmt.Println("End of round", r, "-", defender.name, "HP:", defender.currentHP, "Attacker HP:", attacker.currentHP)

		// визначення результату раунду
		if defender.currentHP <= 0 && attacker.currentHP <= 0 {
			stats.draws++
		} else if attacker.currentHP <= 0 {
			stats.playerWins++
		} else if defender.currentHP <= 0 {
			stats.enemyWins++
		} else {
			stats.draws++
		}
	}

	return stats
}

func printSummary(stats BattleStats) {
	fmt.Println("\n=== Battle summary ===")
	fmt.Println("Total rounds:", stats.totalRounds)
	fmt.Println("Defender wins:", stats.playerWins)
	fmt.Println("Attacker wins:", stats.enemyWins)
	fmt.Println("Draws:", stats.draws)
	fmt.Println("Critical hits:", stats.critHits)

	if stats.playerWins > stats.enemyWins {
		fmt.Println("Result: Defender загалом утримав сервер")
	} else if stats.enemyWins > stats.playerWins {
		fmt.Println("Result: Атакуючий загалом прорвав оборону")
	} else {
		fmt.Println("Result: Баланс сил, потрібні додаткові тренування")
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	fmt.Println("Battle simulation started at", time.Now())

	rounds := 3

	stats := simulateBattle(rounds)

	printSummary(stats)
}
