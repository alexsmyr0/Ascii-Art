package internal

import (
	"sync"
)

var instance *LocalComponents
var once sync.Once

type LocalComponents struct {
}

// LoadLocalComponents initializes and returns a singleton instance of LocalComponents.
func LoadLocalComponents() *LocalComponents {
	once.Do(func() {
		instance = &LocalComponents{}
	})
	return instance
}
