package menu

type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}

func Menu() []Dish {
	return []Dish{
		{Name: "Doro Wat", PriceSantim: 45000, IsFasting: false},
		{Name: "Shiro", PriceSantim: 18000, IsFasting: true},
		{Name: "Tibs", PriceSantim: 38000, IsFasting: false},
		{Name: "Misir Wat", PriceSantim: 16000, IsFasting: true},
		{Name: "Kitfo", PriceSantim: 42000, IsFasting: false},
		{Name: "Beyaynet", PriceSantim: 25000, IsFasting: true},
		{Name: "Firfir", PriceSantim: 20000, IsFasting: true},
		{Name: "Chechebsa", PriceSantim: 15000, IsFasting: true},
	}
}
