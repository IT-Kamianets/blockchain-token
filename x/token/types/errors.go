package types

import errorsmod "cosmossdk.io/errors"

// Errors of the token module. The codes are part of the API: clients match
// on them, so never renumber an error.
var (
	ErrInvalidSigner   = errorsmod.Register(ModuleName, 1100, "expected the module authority as signer")
	ErrInvalidAddress  = errorsmod.Register(ModuleName, 1101, "invalid address")
	ErrInvalidDenom    = errorsmod.Register(ModuleName, 1102, "invalid denom")
	ErrDenomExists     = errorsmod.Register(ModuleName, 1103, "denom already exists")
	ErrDenomNotFound   = errorsmod.Register(ModuleName, 1104, "denom not found")
	ErrUnauthorized    = errorsmod.Register(ModuleName, 1105, "not the admin of the denom")
	ErrAdminRenounced  = errorsmod.Register(ModuleName, 1106, "control of the denom was renounced")
	ErrInvalidAmount   = errorsmod.Register(ModuleName, 1107, "invalid amount")
	ErrSupplyCap       = errorsmod.Register(ModuleName, 1108, "amount exceeds the supply cap")
	ErrCreatorNotAllow = errorsmod.Register(ModuleName, 1109, "account may not create denoms")
	ErrInvalidMetadata = errorsmod.Register(ModuleName, 1110, "invalid denom metadata")
	ErrInvalidParams   = errorsmod.Register(ModuleName, 1111, "invalid params")
	ErrBlockedAddress  = errorsmod.Register(ModuleName, 1112, "recipient may not receive funds")
	ErrNoRoleChecker   = errorsmod.Register(ModuleName, 1113, "creator_role is set but the identity module is not in the app")
)

// IsErr reports whether err is, or wraps, one of the errors above.
func IsErr(err, target error) bool {
	return errorsmod.IsOf(err, target)
}
