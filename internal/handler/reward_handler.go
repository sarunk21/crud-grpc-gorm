package handler

import (
	"context"
	"crud-grpc-gorm/internal/model"
	proto "crud-grpc-gorm/proto/reward"
	"strconv"

	"github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type RewardHandler struct {
	proto.UnimplementedRewardServiceServer
	DB *gorm.DB
	Ch *amqp091.Channel
}

func NewRewardHandler(db *gorm.DB, ch *amqp091.Channel) *RewardHandler {
	return &RewardHandler{
		DB: db,
		Ch: ch,
	}
}

func (h *RewardHandler) CreateReward(ctx context.Context, req *proto.CreateRewardRequest) (*proto.CreateRewardResponse, error) {
	reward := model.Reward{
		Name:          req.Name,
		Description:   req.Description,
		PointRequired: int(req.PointRequired),
		Stock:         int(req.Stock),
		IsActive:      req.IsActive,
		ImageURL:      req.ImageUrl,
	}

	if err := h.DB.Create(&reward).Error; err != nil {
		return nil, err
	}

	return &proto.CreateRewardResponse{
		Reward: &proto.Reward{
			Id:            strconv.Itoa(int(reward.ID)),
			Name:          reward.Name,
			Description:   reward.Description,
			PointRequired: int32(reward.PointRequired),
			Stock:         int32(reward.Stock),
			IsActive:      reward.IsActive,
			ImageUrl:      reward.ImageURL,
		},
	}, nil
}

func (h *RewardHandler) GetReward(ctx context.Context, req *proto.GetRewardRequest) (*proto.GetRewardResponse, error) {
	var reward model.Reward
	if err := h.DB.Where("id = ?", req.Id).First(&reward).Error; err != nil {
		return nil, err
	}

	return &proto.GetRewardResponse{
		Reward: &proto.Reward{
			Id:            strconv.Itoa(int(reward.ID)),
			Name:          reward.Name,
			Description:   reward.Description,
			PointRequired: int32(reward.PointRequired),
			Stock:         int32(reward.Stock),
			IsActive:      reward.IsActive,
			ImageUrl:      reward.ImageURL,
		},
	}, nil
}

func (h *RewardHandler) UpdateReward(ctx context.Context, req *proto.UpdateRewardRequest) (*proto.UpdateRewardResponse, error) {
	var reward model.Reward
	if err := h.DB.Where("id = ?", req.Id).First(&reward).Error; err != nil {
		return nil, err
	}

	reward.Name = req.Name
	reward.Description = req.Description
	reward.PointRequired = int(req.PointRequired)
	reward.Stock = int(req.Stock)
	reward.IsActive = req.IsActive
	reward.ImageURL = req.ImageUrl

	if err := h.DB.Save(&reward).Error; err != nil {
		return nil, err
	}

	return &proto.UpdateRewardResponse{
		Reward: &proto.Reward{
			Id:            strconv.Itoa(int(reward.ID)),
			Name:          reward.Name,
			Description:   reward.Description,
			PointRequired: int32(reward.PointRequired),
			Stock:         int32(reward.Stock),
			IsActive:      reward.IsActive,
			ImageUrl:      reward.ImageURL,
		},
	}, nil
}

func (h *RewardHandler) DeleteReward(ctx context.Context, req *proto.DeleteRewardRequest) (*proto.DeleteRewardResponse, error) {
	var reward model.Reward
	if err := h.DB.Where("id = ?", req.Id).First(&reward).Error; err != nil {
		return nil, err
	}

	if err := h.DB.Delete(&reward).Error; err != nil {
		return nil, err
	}

	return &proto.DeleteRewardResponse{
		Success: true,
	}, nil
}

func (h *RewardHandler) ListRewards(ctx context.Context, req *proto.ListRewardsRequest) (*proto.ListRewardsResponse, error) {
	var rewards []model.Reward
	if err := h.DB.Find(&rewards).Error; err != nil {
		return nil, err
	}

	var protoRewards []*proto.Reward
	for _, reward := range rewards {
		protoRewards = append(protoRewards, &proto.Reward{
			Id:            strconv.Itoa(int(reward.ID)),
			Name:          reward.Name,
			Description:   reward.Description,
			PointRequired: int32(reward.PointRequired),
			Stock:         int32(reward.Stock),
			IsActive:      reward.IsActive,
			ImageUrl:      reward.ImageURL,
		})
	}

	return &proto.ListRewardsResponse{
		Rewards: protoRewards,
		Total:   int32(len(rewards)),
	}, nil
}
