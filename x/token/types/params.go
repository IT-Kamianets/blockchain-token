package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// NewParams returns params with a creation fee and a list of allowed
// creators. An empty list lets every account create denoms.
func NewParams(creationFee sdk.Coins, allowedCreators []string) Params {
	return Params{CreationFee: creationFee, AllowedCreators: allowedCreators}
}

// DefaultParams lets every account create denoms for free. Chains usually set
// a creation fee in their native coin through governance or genesis.
func DefaultParams() Params {
	return NewParams(sdk.NewCoins(), nil)
}

// Validate checks the fee and the allowed creators. Addresses are checked
// with the bech32 prefix configured in the SDK.
func (p Params) Validate() error {
	if err := p.CreationFee.Validate(); err != nil {
		return errorsmod.Wrapf(ErrInvalidParams, "creation fee: %v", err)
	}
	seen := make(map[string]struct{}, len(p.AllowedCreators))
	for _, a := range p.AllowedCreators {
		if _, err := sdk.AccAddressFromBech32(a); err != nil {
			return errorsmod.Wrapf(ErrInvalidParams, "allowed creator %q: %v", a, err)
		}
		if _, dup := seen[a]; dup {
			return errorsmod.Wrapf(ErrInvalidParams, "allowed creator %q is listed twice", a)
		}
		seen[a] = struct{}{}
	}
	return nil
}

// MayCreate reports whether an account may create denoms.
func (p Params) MayCreate(creator string) bool {
	if len(p.AllowedCreators) == 0 {
		return true
	}
	for _, a := range p.AllowedCreators {
		if a == creator {
			return true
		}
	}
	return false
}
