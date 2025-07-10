package transport

import (
	proto "auth-service/api/proto/authz"
	"auth-service/internal/authz/ports"
	"auth-service/pkg/infrastructure/database"
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
)

type MyAuthzRoleService struct {
	proto.UnimplementedAuthzRoleServiceServer
	AppService *ports.ServiceImpl
}

func (mas *MyAuthzRoleService) CreateRole(
	ctx context.Context,
	req *proto.CreateRoleRequest,
) (*proto.RegisterRoleResponse, error) {
	newID := database.NewStringID()

	if registerErr := mas.AppService.CreateRole(
		ctx,
		newID,
		req.Name,
		req.Permissions,
	); registerErr != nil {
		return nil, registerErr
	}

	return &proto.RegisterRoleResponse{
		Id: newID,
	}, nil
}

func (mas *MyAuthzRoleService) DeleteRole(
	ctx context.Context,
	req *proto.DeleteRoleRequest,
) (*emptypb.Empty, error) {
	if deleteErr := mas.AppService.DeleteRole(
		ctx,
		req.Id,
	); deleteErr != nil {
		return nil, deleteErr
	}

	return &emptypb.Empty{}, nil
}

func (mas *MyAuthzRoleService) FindRoleByID(
	ctx context.Context,
	req *proto.FindRoleByIDRequest,
) (*proto.Role, error) {
	role, findErr := mas.AppService.GetRoleByID(
		ctx,
		req.Id,
	)
	if findErr != nil {
		return nil, findErr
	}

	return &proto.Role{
		Id:          role.ID,
		Name:        role.Name,
		Permissions: role.Permissions,
	}, nil
}

func (mas *MyAuthzRoleService) FindRoleByName(
	ctx context.Context,
	req *proto.FindRoleByNameRequest,
) (*proto.Role, error) {
	role, findErr := mas.AppService.GetRoleByName(
		ctx,
		req.Name,
	)
	if findErr != nil {
		return nil, findErr
	}

	return &proto.Role{
		Id:          role.ID,
		Name:        role.Name,
		Permissions: role.Permissions,
	}, nil
}
