package transport

import (
	proto "auth-service/api/proto/auth"
	"auth-service/internal/auth/ports"
	"auth-service/pkg/errors"
	"auth-service/pkg/helper/headers"
	"auth-service/pkg/infrastructure/database"
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
)

type MyAuthService struct {
	proto.UnimplementedAuthServiceServer
	AppService *ports.ServiceImpl
}

func (mas *MyAuthService) RegisterUser(
	ctx context.Context,
	req *proto.RegisterUserRequest,
) (*proto.RegisterUserResponse, error) {
	newID := database.NewStringID()

	if registerErr := mas.AppService.RegisterUser(
		ctx,
		newID,
		req.Email,
		req.Password,
	); registerErr != nil {
		return nil, registerErr
	}

	return &proto.RegisterUserResponse{
		Id: newID,
	}, nil
}

func (mas *MyAuthService) LogoutUser(
	ctx context.Context,
	req *proto.LogoutRequest,
) (*emptypb.Empty, error) {
	authHeaders, err := headers.GetAuthHeader(ctx)
	if err != nil {
		return nil, errors.NewAuthenticationError(err)
	}
	if logoutErr := mas.AppService.Logout(
		ctx,
		req.UserID,
		authHeaders.Auth,
		req.RefreshToken,
	); logoutErr != nil {
		return nil, logoutErr
	}

	return &emptypb.Empty{}, nil
}

func (mas *MyAuthService) LoginUser(
	ctx context.Context,
	req *proto.LoginRequest,
) (*proto.LoginResponse, error) {
	sessionToken, refreshToken, loginErr := mas.AppService.Login(
		ctx,
		req.Email,
		req.Password,
	)
	if loginErr != nil {
		return nil, loginErr
	}

	return &proto.LoginResponse{
		SessionToken: sessionToken,
		RefreshToken: refreshToken,
	}, nil
}

func (mas *MyAuthService) RefreshLogin(
	ctx context.Context,
	req *proto.LoginRefreshRequest,
) (*proto.LoginRefreshResponse, error) {
	sessionToken, refreshToken, refreshErr := mas.AppService.RefreshLogin(
		ctx,
		req.RefreshToken,
	)
	if refreshErr != nil {
		return nil, refreshErr
	}

	return &proto.LoginRefreshResponse{
		SessionToken: sessionToken,
		RefreshToken: refreshToken,
	}, nil
}

func (mas *MyAuthService) DeleteUser(
	ctx context.Context,
	req *proto.DeleteUserRequest,
) (*emptypb.Empty, error) {
	if deleteErr := mas.AppService.DeleteUser(ctx, req.Id); deleteErr != nil {
		return nil, deleteErr
	}

	return &emptypb.Empty{}, nil
}

func (mas *MyAuthService) DeleteUserWithPassword(
	ctx context.Context,
	req *proto.DeleteUserWithPasswordRequest,
) (*emptypb.Empty, error) {
	if deleteErr := mas.AppService.DeleteUserWithPassword(
		ctx,
		req.Id,
		req.Password,
	); deleteErr != nil {
		return nil, deleteErr
	}

	return &emptypb.Empty{}, nil
}

func (mas *MyAuthService) GetUser(
	ctx context.Context,
	req *proto.GetUserRequest,
) (*proto.User, error) {
	user, getErr := mas.AppService.GetUserByID(ctx, req.Id)
	if getErr != nil {
		return nil, getErr
	}

	return &proto.User{
		Id:    user.ID,
		Email: user.Email,
	}, nil
}

func (mas *MyAuthService) GetUserByEmail(
	ctx context.Context,
	req *proto.GetUserByEmailRequest,
) (*proto.User, error) {
	user, getErr := mas.AppService.GetUserByEmail(ctx, req.Email)
	if getErr != nil {
		return nil, getErr
	}

	return &proto.User{
		Id:    user.ID,
		Email: user.Email,
	}, nil
}

func (mas *MyAuthService) VerifyEmail(
	ctx context.Context,
	req *proto.VerifyEmailRequest,
) (*emptypb.Empty, error) {
	if verifyErr := mas.AppService.VerifyUser(ctx, req.VerificationCode); verifyErr != nil {
		return nil, verifyErr
	}

	return &emptypb.Empty{}, nil
}
