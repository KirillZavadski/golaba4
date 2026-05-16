package equipment

import "fmt"

type Equipment struct {
	Brand    string
	Year     int
	Price    int
	Material string
}

func NewEquipment(brand string, year int, price int, material string) *Equipment {
	return &Equipment{brand, year, price, material}
}

func (e *Equipment) Show() {
	fmt.Printf("Бренд: %s\nГод: %d\nЦена: %d $\nМатериал: %s\n", e.Brand, e.Year, e.Price, e.Material)
}

func (e *Equipment) SetBrand(b string)    { e.Brand = b }
func (e *Equipment) SetYear(y int)        { e.Year = y }
func (e *Equipment) SetPrice(p int)       { e.Price = p }
func (e *Equipment) SetMaterial(m string) { e.Material = m }