package user

import (
	"context"

	userv1 "github.com/southclementide/web-webnoti/backend/internal/gen/api/user/v1"
)

type UserServer struct {
	userv1.UnimplementedUserServiceServer
}

func (s *UserServer) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	return &userv1.CreateUserResponse{User: &userv1.User{Username: "user01", Role: "admin"}}, nil
}

func (s *UserServer) ListUsers(ctx context.Context, in *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	return &userv1.ListUsersResponse{Users: []*userv1.User{}}, nil
}
