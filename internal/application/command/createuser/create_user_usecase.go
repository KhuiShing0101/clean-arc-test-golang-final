package usecase

import (
	"errors"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/userdm"
)

// CreateUserInput - Input DTO for creating a user
type CreateUserInput struct {
	Name  string
	Email string
}

// CreateUserOutput - Output DTO for created user
type CreateUserOutput struct {
	ID                 string
	Name               string
	Email              string
	Status             string
	CurrentBorrowCount int
	OverdueFees        float64
}

// CreateUserUseCase - Application service for creating users
type CreateUserUseCase struct {
	userRepository userdm.UserRepository
}

// NewCreateUserUseCase - Constructor
func NewCreateUserUseCase(repo userdm.UserRepository) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepository: repo,
	}
}

// Execute - Create a new user
func (uc *CreateUserUseCase) Execute(input CreateUserInput) (*CreateUserOutput, error) {
	// Check if email already exists
	existingUser, err := uc.userRepository.FindByEmail(input.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("ユーザーは既に存在しています")
	}

	// Create new user entity
	user := userdm.NewUser(input.Name, input.Email)

	// Save to repository
	err = uc.userRepository.Save(user)
	if err != nil {
		return nil, err
	}

	// Map domain entity to output DTO
	output := &CreateUserOutput{
		ID:                 user.Id().Value(),
		Name:               user.Name(),
		Email:              user.Email(),
		Status:             string(user.Status()),
		CurrentBorrowCount: 0, // New user has no loans (SSOT: count from LoanRepository)
		OverdueFees:        user.OverdueFees(),
	}

	return output, nil
}
