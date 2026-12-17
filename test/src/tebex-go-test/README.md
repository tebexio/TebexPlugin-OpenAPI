# Tebex Plugin API tests (Golang)

These tests check `plugin-api.yaml` against the Plugin API backend (TebexStorePlugin) and call every operation through the generated Go SDK in `sdks/go`.

```
go test -short ./...   # static tests: no network, no credentials
go test ./...          # also the live tests, when e2e_config.json exists
```

## Static tests

- `spec_test.go` checks the spec itself:
  - every operation is in the test registry (`funcs/registry.go`);
  - the backend's routes are all documented;
  - which operations need the secret key;
  - the success status of each operation.
- `contract_test.go` runs every operation through the gen SDK against an in-process fake API that returns the bodies in `fixtures_test.go`. Each fixture is written from the backend controller or transformer named in its comment, not from the spec. The tests check that:
  - the SDK decodes every body, and the bodies have no undocumented or missing keys;
  - the SDK rejects broken bodies;
  - the requests the SDK sends match what the controllers read;
  - 403 and other error bodies decode into the `Error` model.

`TestBackendRoutes` compares the spec with a snapshot of `routes/api.php`. To check the snapshot is still current, point `PLUGIN_BACKEND_ROUTES` at the backend's routes file:

```
PLUGIN_BACKEND_ROUTES=../../../../../TebexDevEnv/sites/TebexStorePlugin/routes/api.php go test -short -run TestBackendRoutes .
```

## Live tests

The live tests read `e2e_config.json`, which holds a game server's secret key and is git-ignored. Copy `e2e_config.example.json` to `e2e_config.json` and fill in the secret and the variables. Never commit the real file. `baseUrl` can point at a dev environment (for example `https://plugin.dev.tebex.io`).

- `TestEndpoints` (LIVE_001) runs the operations in `order`, in that order. The example order is read-only except `sendStartupAnalytics`, which stores nothing. Mutating operations (`createCoupon`, `deleteCoupon`, `createGiftCard`, `voidGiftCard`, `createBan`, `deleteBan`, `createPayment`, `updatePackage`, `deleteCommands`, ...) change store data: only add them for a test store. `createCoupon` and `createGiftCard` save the new ID for later operations in the same run. `getOnlineCommands` uses the first player from `getDuePlayers`, so it only works when the queue has a player.
- `TestLiveAuth` (LIVE_002) checks that a missing secret and an unknown secret both return 403.
- `TestLiveBoundaries` (LIVE_003) sends invalid input and checks it is rejected with 400. Nothing is written. Some invalid requests can't be built with the SDK (a non-numeric command ID, an event with a missing field), so this test sends those as raw HTTP.

## Requirements and traceability

`requirements.go` is the requirements registry. Tests tag what they cover with `covers(t, "DECODE_001")`. `TestTraceability` runs under `-short` and fails when a requirement has no test, or a tag names a requirement that isn't in the registry. Set `E2E_TRACE_OUT=traceability_matrix.md` to write the matrix (git-ignored).

Accepted constraints:
- The live tests need a game server secret key, which only a store owner has, so they skip when `e2e_config.json` is missing. The static contract tests run without one.
- The fixtures follow the backend source at upstream/master 8de7f6e. When a controller changes, update its fixture and the spec together.
- The generated Go models reject unknown keys (`DisallowUnknownFields`). That makes the contract tests strict, but it also means a Go plugin built on this SDK fails to decode a response if the API adds a key before the spec documents it.
- `/queue/due`, `/discord/invite-links` (internal, for the Discord bot), `/buy/{code}` (a browser redirect) and the deprecated `/payment/{transactionId}` and `/payment/{transactionId}/note` aliases are not documented; `TestBackendRoutes` lists them as excluded.
