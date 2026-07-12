package resources

import _ "embed"

//go:embed config.json
var DefaultConfig []byte

//go:embed config.schema.json
var ConfigSchema []byte
