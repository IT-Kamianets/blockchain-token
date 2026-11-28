package keeper

import (
	"context"

	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// InitGenesis stores the params and the denoms of a genesis state.
func (k Keeper) InitGenesis(ctx context.Context, gs types.GenesisState) error {
	if err := k.Params.Set(ctx, gs.Params); err != nil {
		return err
	}
	for _, d := range gs.Denoms {
		if err := k.setDenom(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis returns the params and every denom, sorted by name.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	gs := &types.GenesisState{Params: params, Denoms: []types.Denom{}}
	err = k.Denoms.Walk(ctx, nil, func(_ string, d types.Denom) (bool, error) {
		gs.Denoms = append(gs.Denoms, d)
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return gs, nil
}
