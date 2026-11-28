package token

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	tokensim "github.com/IT-Kamianets/blockchain-token/x/token/simulation"
	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// Operation weights, overridable through the simulation app params.
const (
	opWeightCreateDenom = "op_weight_msg_token_create_denom"
	opWeightMint        = "op_weight_msg_token_mint"
	opWeightBurn        = "op_weight_msg_token_burn"

	defaultWeightCreateDenom = 30
	defaultWeightMint        = 60
	defaultWeightBurn        = 20
)

// GenerateGenesisState creates the genesis state of a simulation: default
// params and no denoms.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(types.DefaultGenesis())
}

// RegisterStoreDecoder registers nothing: collections decode themselves.
func (AppModule) RegisterStoreDecoder(simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the random messages the simulation sends.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	weight := func(key string, def int) int {
		var w int
		simState.AppParams.GetOrGenerate(key, &w, nil, func(*rand.Rand) { w = def })
		return w
	}
	return []simtypes.WeightedOperation{
		simulation.NewWeightedOperation(weight(opWeightCreateDenom, defaultWeightCreateDenom),
			tokensim.SimulateMsgCreateDenom(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig)),
		simulation.NewWeightedOperation(weight(opWeightMint, defaultWeightMint),
			tokensim.SimulateMsgMint(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig)),
		simulation.NewWeightedOperation(weight(opWeightBurn, defaultWeightBurn),
			tokensim.SimulateMsgBurn(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig)),
	}
}

// ProposalMsgs returns no governance proposals.
func (AppModule) ProposalMsgs(module.SimulationState) []simtypes.WeightedProposalMsg {
	return nil
}
