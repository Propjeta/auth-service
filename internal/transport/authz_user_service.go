package transport

import (
	proto "auth-service/api/proto/authz"
	"auth-service/internal/authz/ports"
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
)

type MyAuthzUserService struct {
	proto.UnimplementedAuthzUserServiceServer
	AppService *ports.ServiceImpl
}

func (mas *MyAuthzUserService) RegisterUser(
	ctx context.Context,
	req *proto.RegisterUserRequest,
) (*proto.RegisterUserResponse, error) {
	if registerErr := mas.AppService.RegisterUser(
		ctx,
		req.UserID,
		req.RoleID,
	); registerErr != nil {
		return nil, registerErr
	}

	return &proto.RegisterUserResponse{
		UserID: req.UserID,
	}, nil
}

func (mas *MyAuthzUserService) DeleteUser(
	ctx context.Context,
	req *proto.DeleteUserRequest,
) (*emptypb.Empty, error) {
	if deleteErr := mas.AppService.DeleteUser(
		ctx,
		req.UserID,
	); deleteErr != nil {
		return nil, deleteErr
	}

	return &emptypb.Empty{}, nil
}

func (mas *MyAuthzUserService) FindUserByID(
	ctx context.Context,
	req *proto.GetUserByIDRequest,
) (*proto.User, error) {
	user, findErr := mas.AppService.GetUserByID(
		ctx,
		req.UserID,
	)
	if findErr != nil {
		return nil, findErr
	}

	return &proto.User{
		UserID: user.UserID,
		RoleID: user.RoleID,
	}, nil
}

func (mas *MyAuthzUserService) FindUserByRoleID(
	ctx context.Context,
	req *proto.GetUsersByRoleRequest,
) (*proto.GetUsersByRoleResponse, error) {
	users, findErr := mas.AppService.GetUserByRole(
		ctx,
		req.RoleID,
	)
	if findErr != nil {
		return nil, findErr
	}
	userList := make([]*proto.User, 0, len(users))
	for i := 0; i < len(users); i++ {
		userList = append(userList, &proto.User{
			UserID: users[i].UserID,
			RoleID: users[i].RoleID,
		})

	}
	return &proto.GetUsersByRoleResponse{
		Users: userList,
	}, nil
}
