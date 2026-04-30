package main

import (
	"fmt"
	"strings"
)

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

	chessboard(boardsize, whiteplayer, blackplayer)

}
func chessboard(size int, whitename string, blackname string) {
	printcolumnletters(size)
	printborder(size)
	for row := 0; row < size; row++ {
		fmt.Printf("%2d ", row+1)

		for col := 0; col < size; col++ {
			simbol := chesscell(row, col, size)
			fmt.Printf("| %s ", simbol)
		}
		fmt.Println("|")
		printborder(size)
	}
	printcolumnletters(size)
	fmt.Printf("\n%s Белые против %s Черные\n", whitename, blackname)
	fmt.Printf("Размер доски: %dx%d\n", size, size)
}
func printcolumnletters(size int) {
	fmt.Print("   ")
	for i := 0; i < size; i++ {
		letter := string(rune('A' + i))
		fmt.Printf("  %s ", letter)
	}
	fmt.Println()
}

// печатаем горизонтальные поля
func printborder(size int) {
	fmt.Print("   ")
	fmt.Print(strings.Repeat("+---", size))
	fmt.Println("+")
}

// расставляем пешки
func chesscell(row, col, size int) string {

	if row > 1 && row < size-2 {
		return " "
	}
	if row == 0 {
		return backrowcell(col, "black")
	}
	if row == 1 {
		return "♟"
	}

	if row == size-1 {
		return backrowcell(col, "white")
	}
	if row == size-2 {
		return "♙"
	}

	return " "
}

// расставляем остальные фигуры
func backrowcell(col int, color string) string {
	piecetype := col % 8
	if color == "white" {
		if piecetype == 0 || piecetype == 7 {
			return "♖"
		}
		if piecetype == 1 || piecetype == 6 {
			return "♘"
		}
		if piecetype == 2 || piecetype == 5 {
			return "♗"
		}
		if piecetype == 3 {
			return "♕"
		}
		if piecetype == 4 {
			return "♔"
		}
	}
	if color == "black" {
		if piecetype == 0 || piecetype == 7 {
			return "♜"
		}
		if piecetype == 1 || piecetype == 6 {
			return "♞"
		}
		if piecetype == 2 || piecetype == 5 {
			return "♝"
		}
		if piecetype == 3 {
			return "♛"
		}
		if piecetype == 4 {
			return "♚"
		}
	}
	return " "
}
