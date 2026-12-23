package handler

import (
	"net/http"
	"strings"

	"github.com/HoanNghi16/rentix-services/api-gateway/internal/employeeclient"
	"github.com/HoanNghi16/rentix-services/api-gateway/internal/middleware"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type employeeHandler struct{ employee *employeeclient.Client }

func RegisterEmployeeRoutes(router gin.IRouter, employee *employeeclient.Client, accessSecret string) {
	routes := router.Group("/employee")
	routes.Use(middleware.AuthMiddleware(accessSecret))
	routes.GET("/employees", (&employeeHandler{employee: employee}).getEmployees)
	routes.POST("/employees", (&employeeHandler{employee: employee}).createEmployee)
}

type createEmployeeRequest struct {
	Email       string  `json:"email" binding:"required,email"`
	Name        string  `json:"name" binding:"required"`
	Phone       string  `json:"phone" binding:"required"`
	Gender      string  `json:"gender" binding:"required"`
	DateOfBirth string  `json:"date_of_birth" binding:"required"`
	ComplexIDs  []int64 `json:"complex_ids"`
}

func (handler *employeeHandler) createEmployee(c *gin.Context) {
	var input createEmployeeRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Email) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Phone) == "" || strings.TrimSpace(input.Gender) == "" || strings.TrimSpace(input.DateOfBirth) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error_code": "INVALID_INPUT", "message": "email, name, phone, gender, and date_of_birth are required"})
		return
	}
	ownerID, ok := middleware.AuthenticatedUserID(c)
	if !ok || ownerID > uint64(^uint64(0)>>1) {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "UNAUTHENTICATED", "message": "valid bearer token required"})
		return
	}
	role, ok := middleware.AuthenticatedRole(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "UNAUTHENTICATED", "message": "valid bearer token required"})
		return
	}
	if role != "owner" {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "FORBIDDEN", "message": "only owners can create employees"})
		return
	}
	response, err := handler.employee.CreateEmployee(c.Request.Context(), &employeeclient.CreateEmployeeRequest{
		OwnerID: int64(ownerID), Email: strings.TrimSpace(input.Email), Name: strings.TrimSpace(input.Name),
		Phone: strings.TrimSpace(input.Phone), Gender: strings.TrimSpace(input.Gender),
		DateOfBirth: strings.TrimSpace(input.DateOfBirth), ComplexIDs: input.ComplexIDs,
	})
	if err != nil {
		writeEmployeeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response)
}

func (handler *employeeHandler) getEmployees(c *gin.Context) {
	ownerID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "UNAUTHENTICATED", "message": "valid bearer token required"})
		return
	}
	role, ok := middleware.AuthenticatedRole(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "UNAUTHENTICATED", "message": "valid bearer token required"})
		return
	}
	response, err := handler.employee.GetEmployees(c.Request.Context(), &employeeclient.GetEmployeesRequest{
		OwnerID: ownerID, Role: role,
	})
	if err != nil {
		writeEmployeeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func writeEmployeeGRPCError(c *gin.Context, err error) {
	switch status.Code(err) {
	case codes.InvalidArgument:
		c.JSON(http.StatusBadRequest, gin.H{"error_code": "INVALID_INPUT", "message": "request is invalid"})
	case codes.PermissionDenied:
		c.JSON(http.StatusForbidden, gin.H{"error_code": "FORBIDDEN", "message": "only owners can access employees"})
	case codes.Unauthenticated:
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "UNAUTHENTICATED", "message": "valid bearer token required"})
	case codes.Unavailable, codes.DeadlineExceeded:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error_code": "EMPLOYEE_UNAVAILABLE", "message": "employee service is unavailable"})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error_code": "EMPLOYEE_REQUEST_FAILED", "message": "employee request failed"})
	}
}
