#!/bin/bash

# Set environment variables
export MCP_SERVER_NAME="multidb"
export CURSOR_EDITOR=1

# Get the absolute path of the script's directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
SERVER="$SCRIPT_DIR/server"
CONFIG_FILE="$SCRIPT_DIR/config.json"
if [[ ! -x "$SERVER" ]]; then
  SERVER="$SCRIPT_DIR/../../bin/server"
fi
if [[ ! -f "$CONFIG_FILE" ]]; then
  CONFIG_FILE="$SCRIPT_DIR/../../config.json"
fi

# Display startup message
echo "Starting DB MCP Server for Cursor..." >&2
echo "Config file: $CONFIG_FILE" >&2
echo "MCP Server Name: $MCP_SERVER_NAME" >&2

# Run the server in cursor mode with stdio transport
echo "Starting server..." >&2
exec "$SERVER" -t stdio -c "$CONFIG_FILE" "$@"
