package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListNetworkInput struct{}

type ListNetworkOuput struct {
	Networks []*domain.Network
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
	var networks []*domain.Network
	var err error

	networks, err = uc.networkRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return &ListNetworkOuput{
		Networks: networks,
	}, nil
}
