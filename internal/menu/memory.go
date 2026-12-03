package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: Menu(),
	}
}

func (m *MemoryStore) All() []Dish {
	return m.dishes
}

func (m *MemoryStore) ByID(id string) (Dish, error) {
	for _, dish := range m.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}

	return Dish{}, ErrNotFound
}
