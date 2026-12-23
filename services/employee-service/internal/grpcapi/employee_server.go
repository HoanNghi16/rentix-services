package grpcapi

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HoanNghi16/rentix-services/employee-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type employeeServer struct{ service *service.EmpService }

func NewEmployeeServer(employeeService *service.EmpService) EmployeeServiceServer {
	return &employeeServer{service: employeeService}
}

func (server *employeeServer) CreateEmployee(ctx context.Context, request *CreateEmployeeRequest) (*CreateEmployeeResponse, error) {
	if request == nil || request.OwnerID <= 0 || uint64(request.OwnerID) > uint64(^uint(0)) {
		return nil, status.Error(codes.InvalidArgument, "owner ID is required")
	}
	if strings.TrimSpace(request.Email) == "" || strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.Phone) == "" || strings.TrimSpace(request.Gender) == "" {
		return nil, status.Error(codes.InvalidArgument, "employee details are required")
	}
	dateOfBirth, err := time.Parse("2006-01-02", request.DateOfBirth)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "date_of_birth must use YYYY-MM-DD")
	}
	complexIDs := make([]uint, 0, len(request.ComplexIDs))
	for _, id := range request.ComplexIDs {
		if id <= 0 || uint64(id) > uint64(^uint(0)) {
			return nil, status.Error(codes.InvalidArgument, "complex_ids must contain positive integers")
		}
		complexIDs = append(complexIDs, uint(id))
	}
	employee, err := server.service.CreateEmployee(ctx, uint(request.OwnerID), strings.TrimSpace(request.Email), strings.TrimSpace(request.Name), strings.TrimSpace(request.Phone), strings.TrimSpace(request.Gender), dateOfBirth, complexIDs)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, status.FromContextError(err).Err()
		}
		if err.Error() == "invalid employee data" {
			return nil, status.Error(codes.InvalidArgument, "employee details are required")
		}
		return nil, status.Error(codes.Internal, "could not create employee")
	}
	result := &Employee{
		UserID: uint64(employee.UserID), OwnerID: uint64(employee.OwnerID), FullName: employee.FullName,
		Email: employee.Email, Phone: employee.Phone, Gender: employee.Gender,
		Assignments: make([]*EmployeeAssignment, 0, len(employee.Assignments)),
	}
	if employee.DateOfBirth != nil {
		result.DateOfBirth = employee.DateOfBirth.Format("2006-01-02")
	}
	for _, complexID := range complexIDs {
		result.Assignments = append(result.Assignments, &EmployeeAssignment{ComplexID: uint64(complexID)})
	}
	return &CreateEmployeeResponse{Message: "employee created", Ok: true, Employee: result}, nil
}

func (server *employeeServer) GetEmployees(_ context.Context, request *GetEmployeesRequest) (*GetEmployeesResponse, error) {
	if request == nil || request.OwnerID == 0 || request.OwnerID > uint64(^uint(0)) {
		return nil, status.Error(codes.InvalidArgument, "owner ID is required")
	}
	employees, err := server.service.GetEmployees(uint(request.OwnerID), request.Role)
	if err != nil {
		if err == service.ErrForbidden {
			return nil, status.Error(codes.PermissionDenied, "only owners can access employees")
		}
		return nil, status.Error(codes.Internal, "could not load employees")
	}
	response := &GetEmployeesResponse{Employees: make([]*Employee, 0, len(employees))}
	for _, employee := range employees {
		item := &Employee{
			UserID: uint64(employee.UserID), FullName: employee.FullName,
			Phone: employee.Phone, Email: employee.Email,
			Assignments: make([]*EmployeeAssignment, 0, len(employee.Assignments)),
		}
		for _, assignment := range employee.Assignments {
			item.Assignments = append(item.Assignments, &EmployeeAssignment{
				ComplexID: uint64(assignment.ComplexID),
			})
		}
		response.Employees = append(response.Employees, item)
	}
	return response, nil
}
