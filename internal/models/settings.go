package models

// Permissions represents tool access control settings
type Permissions struct {
	Allow []string `json:"allow"`
	Deny  []string `json:"deny"`
	Ask   []string `json:"ask"`
}

// Plugin represents an enabled plugin configuration
type Plugin struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

// MCPServer represents an MCP server configuration
type MCPServer struct {
	Name    string                 `json:"name"`
	Command string                 `json:"command"`
	Args    []string               `json:"args"`
	Env     map[string]string      `json:"env,omitempty"`
	Extra   map[string]interface{} `json:"extra,omitempty"`
}

// StatusLine represents status line configuration
type StatusLine struct {
	Enabled bool              `json:"enabled"`
	Format  string            `json:"format,omitempty"`
	Extra   map[string]string `json:"extra,omitempty"`
}

// Settings represents global Claude configuration from ~/.claude/settings.json
type Settings struct {
	Permissions    Permissions          `json:"permissions"`
	EnabledPlugins map[string]bool      `json:"enabledPlugins"`
	MCPServers     []MCPServer          `json:"mcpServers"`
	StatusLine     *StatusLine          `json:"statusLine,omitempty"`
	Extra          map[string]interface{} `json:"-"`
}
