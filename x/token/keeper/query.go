package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

type queryServer struct {
	k Keeper
}

// NewQueryServerImpl returns the query service of the module.
func NewQueryServerImpl(k Keeper) types.QueryServer {
	return queryServer{k: k}
}

var _ types.QueryServer = queryServer{}

func (q queryServer) Params(ctx context.Context, req *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	p, err := q.k.Params.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryParamsResponse{Params: p}, nil
}

func (q queryServer) Denom(ctx context.Context, req *types.QueryDenomRequest) (*types.QueryDenomResponse, error) {
	if req == nil || req.Denom == "" {
		return nil, status.Error(codes.InvalidArgument, "denom is required")
	}
	d, err := q.k.Denoms.Get(ctx, req.Denom)
	if errors.Is(err, collections.ErrNotFound) {
		return nil, status.Errorf(codes.NotFound, "denom %s not found", req.Denom)
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryDenomResponse{Denom: d}, nil
}

func (q queryServer) Denoms(ctx context.Context, req *types.QueryDenomsRequest) (*types.QueryDenomsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	denoms, page, err := query.CollectionPaginate(ctx, q.k.Denoms, req.Pagination,
		func(_ string, d types.Denom) (types.Denom, error) { return d, nil })
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryDenomsResponse{Denoms: denoms, Pagination: page}, nil
}

func (q queryServer) DenomsFromCreator(ctx context.Context, req *types.QueryDenomsFromCreatorRequest) (*types.QueryDenomsFromCreatorResponse, error) {
	if req == nil || req.Creator == "" {
		return nil, status.Error(codes.InvalidArgument, "creator is required")
	}
	if _, err := q.k.addressCodec.StringToBytes(req.Creator); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "creator: %v", err)
	}
	denoms, page, err := query.CollectionPaginate(ctx, q.k.CreatorDenoms, req.Pagination,
		func(key collections.Pair[string, string], _ collections.NoValue) (string, error) {
			return key.K2(), nil
		},
		query.WithCollectionPaginationPairPrefix[string, string](req.Creator))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryDenomsFromCreatorResponse{Denoms: denoms, Pagination: page}, nil
}
