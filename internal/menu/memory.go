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

func (m *MemoryStore) UpdateImage(id, key, contentType string) (Dish, error) {
	for i := range m.dishes {
		if m.dishes[i].ID == id {
			m.dishes[i].ImageKey = key
			m.dishes[i].ImageType = contentType
			m.dishes[i].ImageURL = "/v1/dishes/" + id + "/image"

			return m.dishes[i], nil
		}
	}

	return Dish{}, ErrNotFound
}
