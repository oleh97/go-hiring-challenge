package domain

type Product struct {
	ID       uint
	Code     string
	Name     string
	Price    Money
	Category Category
	Variants []Variant
}
