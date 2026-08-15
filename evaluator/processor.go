package evaluator

import (
	"context"
	"example.com/go55/flag"
)

func Process(ctx context.Context, values []flag.RolloutRule, deliver func(flag.RolloutRule) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select { case <-ctx.Done(): return ctx.Err(); default: }
		if _, ok := seen[value.ID]; ok { continue }
		seen[value.ID] = struct{}{}
		if err := flag.Validate(value); err != nil { return err }
		if err := deliver(value.Clone()); err != nil { return err }
	}
	return nil
}
