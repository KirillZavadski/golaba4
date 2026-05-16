package snowboard

import (
	"fmt"
	"local/equipment"
)

type Snowboard struct {
	equipment.Equipment
	Length int
	Style  string
	Flex   int
}

func NewSnowboard(brand string, year int, price int, material string, length int, style string, flex int) *Snowboard {
	return &Snowboard{*equipment.NewEquipment(brand, year, price, material), length, style, flex}
}

func (s *Snowboard) Show() {
	flexText := "Мягкий"
	if s.Flex >= 7 {
		flexText = "Жесткий"
	} else if s.Flex >= 4 {
		flexText = "Средний"
	}
	fmt.Printf("Бренд: %s\nГод: %d\nЦена: %d $\nМатериал: %s\nДлина: %d см\nСтиль: %s\nЖесткость: %s (%d/10)\n",
		s.Brand, s.Year, s.Price, s.Material, s.Length, s.Style, flexText, s.Flex)
}

func (s *Snowboard) SetLength(l int)  { s.Length = l }
func (s *Snowboard) SetStyle(st string) { s.Style = st }
func (s *Snowboard) SetFlex(f int)    { s.Flex = f }