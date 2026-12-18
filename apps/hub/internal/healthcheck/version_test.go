package healthcheck_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/abgeo/maroid/apps/hub/internal/buildinfo"
)

// SHELL-SC-007: The readiness reports the version that the build stamped on the hub.
//
//nolint:paralleltest // the test sets the version of the process, which every test reads.
func TestTheReadinessReportsTheVersionOfTheHub(t *testing.T) {
	stamped := buildinfo.Version
	buildinfo.Version = "1.4.0"

	t.Cleanup(func() { buildinfo.Version = stamped })

	service := newService(
		t,
		identityProvider(t, http.StatusOK),
		secretStore(t, unsealed, http.StatusOK),
	)

	assert.Equal(t, "1.4.0", service.Readiness(t.Context()).Component.Version)
	assert.Equal(t, "1.4.0", service.Liveness(t.Context()).Component.Version)
}
