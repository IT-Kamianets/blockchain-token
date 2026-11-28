# 1. An own token module instead of an existing tokenfactory

Date: 2026-11-28. Status: accepted.

## Context

The framework needs accounts to create additional tokens on a chain: create a
denom, mint, burn, set metadata, cap the supply, hand over or renounce control.
The tokenfactory design from Osmosis already covers most of this, and the
framework prefers configuring maintained code over copying it.

The framework targets Cosmos SDK v0.55. The candidates in November 2026:

| Module | Cosmos SDK | Notes |
|---|---|---|
| `github.com/cosmos/tokenfactory` | v0.54.4 | No license file in the repository; Osmosis protobuf packages (`osmosis.tokenfactory.v1beta1`); no supply cap. |
| `github.com/strangelove-ventures/tokenfactory` | v0.50 | Last release July 2024. |
| `CosmWasm/token-factory` | old | Archived. |
| Osmosis `x/tokenfactory` | Osmosis fork | Bound to the Osmosis chain and its SDK fork. |

## Decision

Write a small module, `itkamianets.token.v1`, that follows the tokenfactory
design where it fits:

- the same denom naming, `factory/{creator}/{subdenom}`, through
  `blockchain-core/denom`, so clients that know tokenfactory denoms read ours;
- the same admin model: the creator is the admin, and an empty admin means
  control was renounced;

and adds what the framework needs:

- a supply cap fixed at creation, checked on every mint;
- an allow list of creators as a parameter, and since v0.2.0 a creator role
  checked through `blockchain-identity`;
- events and errors named with the framework conventions.

It leaves out what nobody asked for yet: force transfers, before-send hooks and
minting to module accounts.

## Consequences

- No license risk and no dependency that lags behind the SDK release the
  framework pins.
- The framework maintains the module, its migrations and its security review.
- If a maintained, licensed tokenfactory reaches the pinned SDK line and covers
  the cap, this decision is revisited; the denom naming keeps a later
  migration of balances unnecessary, because balances live in the bank module.
