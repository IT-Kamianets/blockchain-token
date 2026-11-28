package types

import (
	"fmt"

	"github.com/IT-Kamianets/blockchain-core/denom"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// DefaultGenesis is the genesis state with default params and no denoms.
func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams(), Denoms: []Denom{}}
}

// Validate checks the params and every denom: its name, that the creator in
// the name is the stored creator, the admin and the supply cap.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(gs.Denoms))
	for _, d := range gs.Denoms {
		if _, dup := seen[d.Denom]; dup {
			return fmt.Errorf("denom %s is listed twice", d.Denom)
		}
		seen[d.Denom] = struct{}{}
		if err := d.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks one denom record.
func (d Denom) Validate() error {
	creator, _, err := denom.Parse(d.Denom)
	if err != nil {
		return fmt.Errorf("denom %q: %w", d.Denom, err)
	}
	if creator != d.Creator {
		return fmt.Errorf("denom %s: creator %q does not match the name", d.Denom, d.Creator)
	}
	if _, err := sdk.AccAddressFromBech32(d.Creator); err != nil {
		return fmt.Errorf("denom %s: creator: %w", d.Denom, err)
	}
	if d.Admin != "" {
		if _, err := sdk.AccAddressFromBech32(d.Admin); err != nil {
			return fmt.Errorf("denom %s: admin: %w", d.Denom, err)
		}
	}
	if d.MaxSupply.IsNil() || d.MaxSupply.IsNegative() {
		return fmt.Errorf("denom %s: max supply must be zero (no cap) or positive", d.Denom)
	}
	return nil
}

// HasCap reports whether the supply of the denom is capped.
func (d Denom) HasCap() bool {
	return !d.MaxSupply.IsNil() && d.MaxSupply.IsPositive()
}
