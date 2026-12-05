package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: Menu(),
	}
}

func (m *MemoryStore) Page(query Query, page, limit int) ([]Dish, int, error) {
	dishes := Filter(m.dishes, query)
	total := len(dishes)

	start := (page - 1) * limit

	if start >= total {
		return []Dish{}, total, nil
	}

	end := min(start+limit, total)

	return dishes[start:end], total, nil
}

func (m *MemoryStore) ByID(id string) (Dish, error) {
	for _, dish := range m.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}

	return Dish{}, ErrNotFound
}
