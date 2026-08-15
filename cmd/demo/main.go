package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go55/flag"
	"example.com/go55/evaluator"
)

func main() {
	v := flag.RolloutRule{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := evaluator.Process(context.Background(), []flag.RolloutRule{v}, func(got flag.RolloutRule) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
