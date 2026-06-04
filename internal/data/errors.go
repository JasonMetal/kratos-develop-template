package data

import "errors"

var errInfraDisabled = errors.New("infrastructure is disabled in config (enabled=false)")
