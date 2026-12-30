package user

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

type NotificationPreferences struct {
	OrderUpdates    bool
	DeliveryUpdates bool
	Promotions      bool
}

type User struct {
	ID           string
	Phone        string
	Role         Role
	PasswordHash string
	Preferences  NotificationPreferences
}
