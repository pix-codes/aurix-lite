package domain

type Role string

const (
	RoleCustomer Role = "customer"
	RoleStaff    Role = "staff"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         Role
	FullName     string
}
