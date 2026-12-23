package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/HoanNghi16/rentix-services/employee-service/internal/clients/authclient"
	"github.com/HoanNghi16/rentix-services/employee-service/internal/model"
	"github.com/HoanNghi16/rentix-services/employee-service/internal/repository"
)

var ErrForbidden = errors.New("FORBIDDEN")

type EmpService struct {
	repo *repository.EmpRepo
	auth *authclient.Client
}

func NewService(repo *repository.EmpRepo, auth *authclient.Client) *EmpService {
	return &EmpService{repo: repo, auth: auth}
}

func (service *EmpService) CreateMember(ctx context.Context, email string, role string) (*authclient.CreateMemberResponse, error) {
	return service.auth.CreateMember(ctx, &authclient.CreateMemberRequest{Email: email, Role: role})
}

func (service *EmpService) GetEmployees(ownerID uint, role string) ([]model.Employee, error) {
	if role != "owner" {
		return nil, ErrForbidden
	}
	return service.repo.GetEmployees(ownerID)
}

//   int64 owner_id = 1;
//   string email = 2;
//   string name = 3;
//   string phone = 4;
//   string gender = 5;
//   date date_of_birth = 6;
//   repeated int64 complex_ids = 7;

func (service *EmpService) CreateEmployee(ctx context.Context, ownerID uint, email string, name string, phone string, gender string, dateOfBirth time.Time, complex_ids []uint) (*model.Employee, error) {
	if ownerID == 0 || email == "" || name == "" || phone == "" || gender == "" || dateOfBirth.IsZero() {
		return nil, errors.New("invalid employee data")
	}
	user, err := service.CreateMember(ctx, email, "employee")
	if err != nil {
		log.Print(err)
		return nil, err
	}

	emp := model.Employee{
		UserID:      uint(user.UserId),
		OwnerID:     ownerID,
		FullName:    name,
		Phone:       phone,
		Gender:      gender,
		DateOfBirth: &dateOfBirth,
		Email:       email,
	}

	return service.repo.CreateEmployee(emp, complex_ids)

}
