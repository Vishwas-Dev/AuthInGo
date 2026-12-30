package dto

type GetUserByIdRequestDTO struct {
	Id int64 `json:"id" validate:"required"`
}

type CreateUserRequestDTO struct {
	UserName string `json:"username" validate:"required,username"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}
type LoginUserRequesttDTO struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}
