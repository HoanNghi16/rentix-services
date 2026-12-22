package service

import (
	"github.com/HoanNghi16/rentix-services/tenancy-service/internal/model"
	"github.com/HoanNghi16/rentix-services/tenancy-service/internal/repository"
)

type TenancyService struct {
	repo repository.TenancyRepo
}

func NewTenancyService(repo repository.TenancyRepo) *TenancyService {
	return &TenancyService{repo: repo}
}

// GET /tenacy/tenants?cid=UINT&rid=UINT
func (service *TenancyService) GetTenants(complexID uint, roomID uint) ([]model.Tenant, error){
	if (roomID ==0){
		return service.repo.GetTenantsByComplex(complexID)
	} else {
		return service.repo.GetTenantsByRoom(complexID, roomID)
	}
}