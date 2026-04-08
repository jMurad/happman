package dto

import "happman/internal/domain"

func ToUserResponse(u domain.User) UserResponse {
	return UserResponse{
		Username: u.Username,
		Role:     u.Role,
	}
}

func ToVlessResponse(v domain.Vless) VlessResponse {
	return VlessResponse{
		Payload: v.Payload,
	}
}
