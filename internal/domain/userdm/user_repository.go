package userdm

// Repository interface defined in domain layer
type UserRepository interface {
	Save(user *User) error
	FindById(id *UserID) (*User, error)
	FindByEmail(email string) (*User, error)
	FindAll() ([]*User, error)
	Delete(id *UserID) error
	FindUsersWithOverdueFees() ([]*User, error)
}