package domain

type Variant struct {
	ID    uint
	Code  string
	Name  string
	Price *Money // optional
}

func (v Variant) EffectivePrice(productPrice Money) Money {
	if v.Price != nil {
		return *v.Price
	}
	return productPrice
}
