package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListNetworkInput struct {
	Page  int
	Limit int
}

type ListNetworkOuput struct {
	Networks []*entity.Network
	Total    int
}

type ListNetworkUseCase struct {
	networkRepository ports.NetworkRepository
}

func NewListNetworkUseCase(networkRepository ports.NetworkRepository) *ListNetworkUseCase {
	return &ListNetworkUseCase{
		networkRepository: networkRepository,
	}
}

func (uc *ListNetworkUseCase) Execute(ctx context.Context, input ListNetworkInput) (*ListNetworkOuput, error) {
	var networks []*entity.Network
	var err error

	var totalCount int64

	if input.Page < 1 {
		input.Page = 1
	}
	offset := (input.Page - 1) * input.Limit

	networks, totalCount, err = uc.networkRepository.FindAll(ctx, input.Limit, offset)
	if err != nil {
		return nil, err
	}

	return &ListNetworkOuput{
		Networks: networks,
		Total:    int(totalCount),
	}, nil
}
