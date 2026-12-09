package user

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

type User struct {
	ID           string
	Phone        string
	Role         Role
	PasswordHash string
}
