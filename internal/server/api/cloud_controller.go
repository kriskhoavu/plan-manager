package api

import "kode-stream/internal/system"

type cloudController struct {
	runtimeConfig system.RuntimeConfig
	available     bool
}
