package db

import (
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/domain"
	"github.com/shopspring/decimal"
)

const defaultCurrency = "EUR"

func moneyFromDecimal(d decimal.Decimal) domain.Money {
	cents := d.Mul(decimal.NewFromInt(100)).Round(0).IntPart()
	return domain.NewMoney(cents, defaultCurrency)
}

func decimalFromMoney(m domain.Money) decimal.Decimal {
	return decimal.NewFromInt(m.AmountMinor()).Div(decimal.NewFromInt(100))
}

func toDomainCategory(m CategoryModel) domain.Category {
	return domain.Category{ID: m.ID, Code: m.Code, Name: m.Name}
}

func toDomainVariant(m VariantModel) domain.Variant {
	var price *domain.Money
	if m.Price != nil {
		p := moneyFromDecimal(*m.Price)
		price = &p
	}
	return domain.Variant{
		ID:    m.ID,
		Code:  m.SKU,
		Name:  m.Name,
		Price: price,
	}
}

func toDomainProduct(m ProductModel, withVariants bool) domain.Product {
	p := domain.Product{
		ID:       m.ID,
		Code:     m.Code,
		Price:    moneyFromDecimal(m.Price),
		Category: toDomainCategory(m.Category),
	}
	if withVariants {
		p.Variants = make([]domain.Variant, len(m.Variants))
		for i := range m.Variants {
			p.Variants[i] = toDomainVariant(m.Variants[i])
		}
	}
	return p
}
