package mcpserver_test

import (
	"log/slog"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/buildinfo"
	"github.com/abgeo/maroid/apps/hub/internal/mcpserver"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
)

// SHELL-SC-007: The MCP server reports the version that the build stamped on the hub.
//
//nolint:paralleltest // the test sets the version of the process, which every test reads.
func TestTheMCPServerReportsTheVersionOfTheHub(t *testing.T) {
	stamped := buildinfo.Version
	buildinfo.Version = "1.4.0"

	t.Cleanup(func() { buildinfo.Version = stamped })

	server := mcpserver.NewServer(
		slog.New(slog.DiscardHandler),
		registry.NewMCPToolRegistry(),
		nil,
		nil,
		nil,
		&stubResolver{},
	)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	serverSession, err := server.Connect(t.Context(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "version-client", Version: testVersion}, nil)

	clientSession, err := client.Connect(t.Context(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = clientSession.Close() })

	assert.Equal(t, "1.4.0", clientSession.InitializeResult().ServerInfo.Version)
}
