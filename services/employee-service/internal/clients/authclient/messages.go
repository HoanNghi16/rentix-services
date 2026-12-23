package authclient

import "fmt"

type CreateMemberRequest struct {
	Email string `protobuf:"bytes,1,opt,name=email,proto3" json:"email,omitempty"`
	Role  string `protobuf:"bytes,2,opt,name=role,proto3" json:"role,omitempty"`
}

func (m *CreateMemberRequest) Reset() { *m = CreateMemberRequest{} }
func (m *CreateMemberRequest) String() string {
	return fmt.Sprintf("CreateMemberRequest{email:%q, role:%q}", m.Email, m.Role)
}
func (*CreateMemberRequest) ProtoMessage() {}

type CreateMemberResponse struct {
	UserId int32 `protobuf:"varint,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (m *CreateMemberResponse) Reset() { *m = CreateMemberResponse{} }
func (m *CreateMemberResponse) String() string {
	return fmt.Sprintf("CreateMemberResponse{user_id:%d}", m.UserId)
}
func (*CreateMemberResponse) ProtoMessage() {}
