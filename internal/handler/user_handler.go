package handler

import (
	"context"
	"fmt"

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

func (h *UserHandler) CreateUser(ctx context.Context, req *proto.CreateUserRequest) (*proto.UserResponse, error) {

	user := model.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	// 🔥 goroutine async publish
	go h.Ch.Publish(
		"",
		"user_created",
		false,
		false,
		amqp091.Publishing{
			ContentType: "text/plain",
			Body:        []byte(fmt.Sprintf("User %d created", user.ID)),
		},
	)

	return &proto.UserResponse{
		Id:    uint64(user.ID),
		Name:  user.Name,
		Email: user.Email,
	}, nil
}
