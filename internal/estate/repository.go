package estate

import "sync"

type vault struct {
	sync.RWMutex
	data map[string]*Estate
}

var EstateVault = vault{
	data: make(map[string]*Estate),
}
