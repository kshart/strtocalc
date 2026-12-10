package main

import (
	"context"
	"log"
	"time"

	"github.com/kshart/strtocalc/parser"
	"golang.org/x/sync/errgroup"
)

// 1+1
// 1+-1
// 1+2*2
// 1/2+3-1*2
// -(1+2)*2
// (1+(1+(1)))
func main() {
	expressions := []string{
		"1/0.0.0",
		"1/0",
		"1+1",
		"2*2",
		"4/2",
		"1-1",
		"1.2-1.3",
		"1.2*1.3",
		"2^2",
		"1+2-3/2+2*4",
		"(12+(123+(1234)))",
		"(12+(123+(1234*3)/2)*1)^2",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	g, gCtx := errgroup.WithContext(ctx)

	for i, expression := range expressions {
		g.Go(func() error {
			// defer func() {
			// 	if x := recover(); x != nil {
			// 		slog.Log(ctx, 1, fmt.Sprint(x))
			// 	}
			// }()

			result, err := parser.Run(expression)

			select {
			case <-time.After(time.Duration(i) * time.Second):
			case <-gCtx.Done():
				return gCtx.Err()
			}

			if err != nil {
				log.Printf("%d %s stoped with error \"%s\"", i, expression, err.Error())
			} else {
				log.Printf("%d %s = %s", i, expression, result)
			}

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		log.Println(err.Error())
	}
	switch gCtx.(type) {
	case nil:
		log.Println("nil")
	case context.Context:
		log.Println("context.Context")
	case error:
		log.Println("error")
	default:
		log.Println("no nil")
	}
}
