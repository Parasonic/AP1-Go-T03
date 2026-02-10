package datasource

import (
	// "test/domain"
	"sync"
)

type storage struct {
	bd sync.Map
}

type storageGame struct {
	uuid string
	field [3][3]int
	isFinished bool
	isDraw bool
	winner int
}


