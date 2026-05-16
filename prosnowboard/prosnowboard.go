package prosnowboard

import (
	"fmt"
	"local/snowboard"
)

type ProSnowboard struct {
	snowboard.Snowboard
	Binding string
	Carbon  bool
	Sponsor string
	Level   int
}

func NewProSnowboard(brand string, year int, price int, material string, length int, style string, flex int, binding string, carbon bool, sponsor string, level int) *ProSnowboard {
	return &ProSnowboard{*snowboard.NewSnowboard(brand, year, price, material, length, style, flex), binding, carbon, sponsor, level}
}

func (p *ProSnowboard) Show() {
	flexText := "Мягкий"
	if p.Flex >= 7 {
		flexText = "Жесткий"
	} else if p.Flex >= 4 {
		flexText = "Средний"
	}
	carbonText := "Нет"
	if p.Carbon {
		carbonText = "Есть"
	}
	levelText := "Любитель"
	if p.Level == 2 {
		levelText = "Профи"
	} else if p.Level == 3 {
		levelText = "Элита"
	}
	fmt.Printf("Бренд: %s\nГод: %d\nЦена: %d $\nМатериал: %s\nДлина: %d см\nСтиль: %s\nЖесткость: %s (%d/10)\nКрепления: %s\nКарбон: %s\nСпонсор: %s\nУровень: %s\n",
		p.Brand, p.Year, p.Price, p.Material, p.Length, p.Style, flexText, p.Flex, p.Binding, carbonText, p.Sponsor, levelText)
}