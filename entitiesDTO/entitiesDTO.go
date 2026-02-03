package entitiesDTO

type AuthDTO struct {
	Email        string
	PasswordHash string
	Role         string
}

type LoginReqDTO struct {
	Email         string `json:"email"`
	PasswordPlain string `json:"password"`
}

type UserRegisterDTO struct {
	Name          string `json:"name"`
	Surname       string `json:"surname"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	PasswordPlain string `json:"password"`
	Role          string `json:"role"`
	JobPosition   string `json:"position"`
	HotelId       int    `json:"hotel_id"`
}

type UserServiceDTO struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Position string `json:"position"`
	HotelId  int    `json:"hotel_id"`
}
