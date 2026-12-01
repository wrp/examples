package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/massive-com/client-go/v3/rest"
	"github.com/massive-com/client-go/v3/rest/gen"
)

func main() {
	cli := rest.NewWithOptions(os.Getenv("MASSIVE_API_KEY"), rest.WithPagination(true))
	opts := &gen.GetStocksAggregatesParams{Adjusted: rest.Ptr(true), Sort: "desc", Limit: rest.Ptr(50)}
	res, err := cli.GetStocksAggregatesWithResponse(context.Background(), "MSFT", 1, "day", "2026-01-01", "2026-01-31", opts)
	if err != nil || rest.CheckResponse(res) != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", res.JSON200)
	for it := rest.NewIteratorFromResponse(cli, res); it.Next(); {
		fmt.Printf("%+v\n", it.Item())
	}
}
