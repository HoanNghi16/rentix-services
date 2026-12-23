package grpcapi

import "fmt"

type CreateEmployeeRequest struct {
	OwnerID     int64   `protobuf:"varint,1,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	Email       string  `protobuf:"bytes,2,opt,name=email,proto3" json:"email,omitempty"`
	Name        string  `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	Phone       string  `protobuf:"bytes,4,opt,name=phone,proto3" json:"phone,omitempty"`
	Gender      string  `protobuf:"bytes,5,opt,name=gender,proto3" json:"gender,omitempty"`
	DateOfBirth string  `protobuf:"bytes,6,opt,name=date_of_birth,json=dateOfBirth,proto3" json:"date_of_birth,omitempty"`
	ComplexIDs  []int64 `protobuf:"varint,7,rep,packed,name=complex_ids,json=complexIds,proto3" json:"complex_ids,omitempty"`
}

func (m *CreateEmployeeRequest) Reset() { *m = CreateEmployeeRequest{} }
func (m *CreateEmployeeRequest) String() string {
	return fmt.Sprintf("CreateEmployeeRequest{owner_id:%d,email:%q}", m.OwnerID, m.Email)
}
func (*CreateEmployeeRequest) ProtoMessage() {}

type CreateEmployeeResponse struct {
	Message  string    `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	Ok       bool      `protobuf:"varint,2,opt,name=ok,proto3" json:"ok,omitempty"`
	Employee *Employee `protobuf:"bytes,3,opt,name=employee,proto3" json:"employee,omitempty"`
}

func (m *CreateEmployeeResponse) Reset() { *m = CreateEmployeeResponse{} }
func (m *CreateEmployeeResponse) String() string {
	return fmt.Sprintf("CreateEmployeeResponse{ok:%t}", m.Ok)
}
func (*CreateEmployeeResponse) ProtoMessage() {}

// These protobuf v1-compatible messages match proto/employee.proto.
type GetEmployeesRequest struct {
	OwnerID uint64 `protobuf:"varint,1,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	Role    string `protobuf:"bytes,2,opt,name=role,proto3" json:"role,omitempty"`
}

func (m *GetEmployeesRequest) Reset() { *m = GetEmployeesRequest{} }
func (m *GetEmployeesRequest) String() string {
	return fmt.Sprintf("GetEmployeesRequest{owner_id:%d}", m.OwnerID)
}
func (*GetEmployeesRequest) ProtoMessage() {}

type EmployeeAssignment struct {
	ComplexID uint64 `protobuf:"varint,1,opt,name=complex_id,json=complexId,proto3" json:"complex_id,omitempty"`
}

func (m *EmployeeAssignment) Reset() { *m = EmployeeAssignment{} }
func (m *EmployeeAssignment) String() string {
	return fmt.Sprintf("EmployeeAssignment{complex_id:%d}", m.ComplexID)
}
func (*EmployeeAssignment) ProtoMessage() {}

type Employee struct {
	UserID      uint64                `protobuf:"varint,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	FullName    string                `protobuf:"bytes,2,opt,name=full_name,json=fullName,proto3" json:"full_name,omitempty"`
	Email       string                `protobuf:"bytes,3,opt,name=email,proto3" json:"email,omitempty"`
	Phone       string                `protobuf:"bytes,4,opt,name=phone,proto3" json:"phone,omitempty"`
	Assignments []*EmployeeAssignment `protobuf:"bytes,5,rep,name=assignments,proto3" json:"assignments,omitempty"`
	OwnerID     uint64                `protobuf:"varint,6,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	Gender      string                `protobuf:"bytes,7,opt,name=gender,proto3" json:"gender,omitempty"`
	DateOfBirth string                `protobuf:"bytes,8,opt,name=date_of_birth,json=dateOfBirth,proto3" json:"date_of_birth,omitempty"`
}

func (m *Employee) Reset()         { *m = Employee{} }
func (m *Employee) String() string { return fmt.Sprintf("Employee{user_id:%d}", m.UserID) }
func (*Employee) ProtoMessage()    {}

type GetEmployeesResponse struct {
	Employees []*Employee `protobuf:"bytes,1,rep,name=employees,proto3" json:"employees,omitempty"`
}

func (m *GetEmployeesResponse) Reset() { *m = GetEmployeesResponse{} }
func (m *GetEmployeesResponse) String() string {
	return fmt.Sprintf("GetEmployeesResponse{employees:%d}", len(m.Employees))
}
func (*GetEmployeesResponse) ProtoMessage() {}
