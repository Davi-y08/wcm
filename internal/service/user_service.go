package service

import (
	"context"
	"net/mail"
	"gerenciamento/internal/domain/user"
	repo "gerenciamento/internal/repository/user"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct{
	repo *repo.UserRepository
}

func hashPassword(pass string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
    if err != nil {
        return "", err
    }
    return string(hash), nil
}

func CheckPassword(hash, pass string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}

func validateEmail(str string) bool {
    _, err := mail.ParseAddress(str)
    return err == nil
}

func NewUserService(repository *repo.UserRepository) *UserService{
	return &UserService{repository}
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*user.User, error){
	if !validateEmail(email){
		return nil, user.ErrEmailInvalid
	}

	u, err := s.repo.GetUserByEmail(ctx, email)

	if err != nil{
		return nil, user.ErrDatabase
	}

	if u == nil{
		return nil, user.ErrUserNotFound
	}

	return u, nil
}

func (s *UserService) GetUserById(ctx context.Context, id uint) (*user.User, error){
	u, err := s.repo.GetUserById(ctx, id)

	if err != nil{
		return nil, user.ErrDatabase
	}

	if u == nil{
		return nil, user.ErrUserNotFound
	}

	return u, nil
}

func (s *UserService) CreateUser(ctx context.Context, email, name, password string) (*user.User, error) {
	if len(password) < 6{
		return nil, user.ErrPasswordTooShort
	}

	if !validateEmail(email){
		return nil, user.ErrEmailInvalid
	}

	if len(name) < 4{
		return nil, user.ErrNameTooShort
	}	

	existing, erro := s.repo.GetUserByEmail(ctx, email)

	if erro != nil {
		return nil, user.ErrDatabase
	}

	if existing != nil{
		return nil, user.ErrEmailAlreadyExists
	}

	hash, err := hashPassword(password)

	if err != nil{
		return nil, user.ErrHashPassword
	}

	new_user := &user.User{
		Name: name,
		Email: email,
		PasswordHash: hash,
		Role: "user",
	}

	if err := s.repo.CreateUser(ctx, new_user); err != nil {
		return nil, user.ErrDatabase
	}

	return new_user, nil
}

func (s *UserService) Login(ctx context.Context, email, senha string) (*user.User, error){
	if email == "" || senha == ""{
		return nil, user.ErrInvalidCredentials
	}

	u, err := s.repo.GetUserByEmail(ctx, email)

	if err != nil{
		return nil, user.ErrDatabase
	}

	if u == nil{
		return nil, user.ErrInvalidCredentials
	}

	pass_hash := u.PasswordHash

	if !CheckPassword(pass_hash, senha){
		return nil, user.ErrInvalidCredentials
	}

	return u, nil
}