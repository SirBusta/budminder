//go:build integration_postgres

// Curing gets copies of the Drying rows on Postgres too (the INSERT ... SELECT
// in copyDryingToCuring).
//
//	go test -tags=integration_postgres -run Postgres ./handlers/...

package handlers_test

import (
	"testing"

	"isley/tests/testutil"
)

func TestClimate_CuringCopiedFromDrying_Postgres(t *testing.T) {
	t.Parallel()
	runCuringCopyChecks(t, testutil.NewTestPostgresDB(t))
}
