package reader_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-sphere/confstore"
	"github.com/go-sphere/confstore/codec"
	"github.com/go-sphere/confstore/provider"
	"github.com/go-sphere/confstore/provider/reader"
)

func ExampleNewStatic() {
	type config struct {
		Addr string `json:"addr"`
		Mode string `json:"mode"`
	}
	cfg := config{Addr: ":8080", Mode: "dev"}
	defaults, err := reader.NewStatic(cfg, codec.JsonCodec())
	if err != nil {
		fmt.Println(err)
		return
	}
	override := reader.NewBytes([]byte(`{"mode":"prod"}`))
	p := provider.NewJSONMerge(defaults, override)
	app, err := confstore.Load[config](p, codec.StrictJsonCodec())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(app.Addr, app.Mode)
	// Output: :8080 prod
}

func ExampleNewReader() {
	p := reader.NewReader(strings.NewReader("addr=:8080"))
	ctx := context.Background()

	first, err := p.Read(ctx)
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	// The io.Reader is drained by the first Read.
	second, err := p.Read(ctx)
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	fmt.Printf("%q %q\n", first, second)
	// Output: "addr=:8080" ""
}

func ExampleNewBytes() {
	p := reader.NewBytes([]byte("addr=:8080"))
	data, err := p.Read(context.Background())
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	data[0] = 'X' // Read returns a copy; the provider is unaffected.
	again, err := p.Read(context.Background())
	if err != nil {
		fmt.Println("read:", err)
		return
	}
	fmt.Println(string(again))
	// Output: addr=:8080
}
