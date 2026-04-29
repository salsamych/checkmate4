package main

import "fmt"

func main() {
	var boardsize int
	var blackplayer string
	var whiteplayer string

	fmt.Print("Введите размер доски: ")
	fmt.Scan(&boardsize)
	fmt.Print("Имя игрока за белых: ")
	fmt.Scan(&whiteplayer)
	fmt.Print("Имя игрока за чёрных: ")
	fmt.Scan(&blackplayer)

}
func printColumnLetters(size int) {
	fmt.Print("   ")
	for i := 0; i < size; i++ {
		letter := string(rune('A' + i))
		fmt.Printf("  %s ", letter)
	}
	fmt.Println()
}
