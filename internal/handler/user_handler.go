package handler

import (
	"context"
	"encoding/json"

	"crud-grpc-gorm/internal/model"
	"crud-grpc-gorm/proto"

	"github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type UserHandler struct {
	proto.UnimplementedUserServiceServer
	DB *gorm.DB
	Ch *amqp091.Channel
}

func NewUserHandler(db *gorm.DB, ch *amqp091.Channel) *UserHandler {
	return &UserHandler{
		DB: db,
		Ch: ch,
	}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *proto.CreateUserRequest) (*proto.UserResponse, error) {

	user := model.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	body, _ := json.Marshal(map[string]interface{}{
		"user_id": user.ID,
	})

	// 🔥 goroutine async publish
	go h.Ch.Publish(
		"",
		"user_created",
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	return &proto.UserResponse{
		Id:    uint64(user.ID),
		Name:  user.Name,
		Email: user.Email,
	}, nil
}
