//go:build integration_postgres

// Zone recording on Postgres: the paused-sensor query, the timestamps and
// the zone setup's new column.
//
//	go test -tags=integration_postgres -run Postgres ./handlers/...

package handlers_test

import (
	"testing"

	"isley/tests/testutil"
)

func TestZoneRecording_SaveReading_Postgres(t *testing.T) {
	t.Parallel()
	runRecordingChecks(t, testutil.NewTestPostgresDB(t))
}
