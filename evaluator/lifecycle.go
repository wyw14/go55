package evaluator

import (
	"time"
	"example.com/go55/registry"
)

func Expire(store *registry.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
