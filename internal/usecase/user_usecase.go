// internal/usecase/user_usecase.go
package usecase

import (
    "errors"
    "go-fiber-crud/internal/domain"
    "go-fiber-crud/internal/repository"
    "golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
    repo repository.UserRepository
}

func NewUserUsecase(r repository.UserRepository) *UserUsecase {
    return &UserUsecase{r}
}

func (u *UserUsecase) Register(user *domain.User) error {
    hashed, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
    user.Password = string(hashed)
    return u.repo.Create(user)
}

func (u *UserUsecase) Login(email, password string) (*domain.User, error) {
    user, err := u.repo.FindByEmail(email)
    if err != nil {
        return nil, errors.New("user not found")
    }

    err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
    if err != nil {
        return nil, errors.New("wrong password")
    }

    return user, nil
}

func (u *UserUsecase) GetProfile(userID int) (*domain.User, error) {
    return u.repo.FindByID(userID)
}