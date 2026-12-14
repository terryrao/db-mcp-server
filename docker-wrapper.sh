#!/bin/bash

# This wrapper script ensures proper STDIO handling for the MCP server in Docker

# Export required environment variables
export MCP_DISABLE_LOGGING=true
export DISABLE_LOGGING=true
export TRANSPORT_MODE=stdio

exec /app/multidb-linux -t stdio
