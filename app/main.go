package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"local/equipment"
	"local/prosnowboard"
	"local/snowboard"
)

func main() {
	r := bufio.NewReader(os.Stdin)
	e := equipment.NewEquipment("Burton", 2023, 500, "алюминий")
	s := snowboard.NewSnowboard("LibTech", 2024, 800, "дерево", 158, "all-mountain", 7)
	p := prosnowboard.NewProSnowboard("Jones", 2025, 1200, "карбон", 162, "freeride", 9, "стрип-ин", true, "RedBull", 3)

	for {
		fmt.Println("\n1.Показать\n2.Изменить ур.1\n3.Изменить ур.2\n4.Изменить ур.3\n0.Выход")
		fmt.Print("Выбор: ")
		ch, _ := r.ReadString('\n')
		ch = strings.TrimSpace(ch)

		switch ch {
		case "1":
			fmt.Println("\n--- УРОВЕНЬ 1 ---")
			e.Show()
			fmt.Println("\n--- УРОВЕНЬ 2 ---")
			s.Show()
			fmt.Println("\n--- УРОВЕНЬ 3 ---")
			p.Show()
		case "2":
			fmt.Print("Бренд: "); e.SetBrand(readStr(r))
			fmt.Print("Год: "); e.SetYear(readInt(r))
			fmt.Print("Цена: "); e.SetPrice(readInt(r))
			fmt.Print("Материал: "); e.SetMaterial(readStr(r))
			fmt.Println("Обновлено!")
		case "3":
			fmt.Print("Бренд: "); s.SetBrand(readStr(r))
			fmt.Print("Год: "); s.SetYear(readInt(r))
			fmt.Print("Цена: "); s.SetPrice(readInt(r))
			fmt.Print("Материал: "); s.SetMaterial(readStr(r))
			fmt.Print("Длина: "); s.SetLength(readInt(r))
			fmt.Print("Стиль: "); s.SetStyle(readStr(r))
			fmt.Print("Жесткость(1-10): "); s.SetFlex(readInt(r))
			fmt.Println("Обновлено!")
		case "4":
			fmt.Print("Бренд: "); p.SetBrand(readStr(r))
			fmt.Print("Год: "); p.SetYear(readInt(r))
			fmt.Print("Цена: "); p.SetPrice(readInt(r))
			fmt.Print("Материал: "); p.SetMaterial(readStr(r))
			fmt.Print("Длина: "); p.SetLength(readInt(r))
			fmt.Print("Стиль: "); p.SetStyle(readStr(r))
			fmt.Print("Жесткость(1-10): "); p.SetFlex(readInt(r))
			fmt.Print("Крепления: "); p.Binding = readStr(r)
			fmt.Print("Карбон(да/нет): "); p.Carbon = readStr(r) == "да"
			fmt.Print("Спонсор: "); p.Sponsor = readStr(r)
			fmt.Print("Уровень(1-3): "); p.Level = readInt(r)
			fmt.Println("Обновлено!")
		case "0":
			return
		}
	}
}

func readStr(r *bufio.Reader) string {
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}

func readInt(r *bufio.Reader) int {
	s, _ := r.ReadString('\n')
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}