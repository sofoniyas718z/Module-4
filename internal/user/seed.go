package user

func SeedUsers(store *MemoryStore) error {
	accounts := []struct {
		id       string
		phone    string
		role     Role
		password string
	}{
		{"user-1", "0911000001", RoleCustomer, "customer123"},
		{"user-2", "0911000002", RoleCourier, "courier123"},
		{"user-3", "0911000003", RoleRestaurant, "restaurant123"},
	}

	for _, account := range accounts {
		hash, err := HashPassword(account.password)
		if err != nil {
			return err
		}

		store.Add(User{
			ID:           account.id,
			Phone:        account.phone,
			Role:         account.role,
			PasswordHash: hash,
			Preferences: NotificationPreferences{
				OrderUpdates:    true,
				DeliveryUpdates: true,
				Promotions:      false,
			},
		})
	}

	return nil
}
