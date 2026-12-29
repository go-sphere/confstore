package confstore_test

import (
	"errors"
	"fmt"

	"github.com/go-sphere/confstore"
	"github.com/go-sphere/confstore/codec"
	"github.com/go-sphere/confstore/provider"
	"github.com/go-sphere/confstore/provider/reader"
)

type AppConf struct {
	Addr string `json:"addr"`
	Mode string `json:"mode"`
}

func Example() {
	p := reader.NewBytes([]byte(`{"addr":"127.0.0.1:8080","mode":"dev"}`))
	cfg, err := confstore.Load[AppConf](p, codec.JsonCodec())
	if err != nil {
		fmt.Println("load:", err)
		return
	}
	fmt.Printf("%+v\n", *cfg)
	// Output: {Addr:127.0.0.1:8080 Mode:dev}
}

func ExampleFill() {
	// Values absent from the data keep their defaults.
	cfg := AppConf{Addr: "127.0.0.1:8080", Mode: "dev"}
	p := reader.NewBytes([]byte(`{"mode":"prod"}`))
	if err := confstore.Fill(p, codec.JsonCodec(), &cfg); err != nil {
		fmt.Println("fill:", err)
		return
	}
	fmt.Printf("%+v\n", cfg)
	// Output: {Addr:127.0.0.1:8080 Mode:prod}
}

func ExampleLoad_merge() {
	base := reader.NewBytes([]byte(`{"addr":"localhost:${PORT}","mode":"${MODE}"}`))
	prod := reader.NewBytes([]byte(`{"mode":"prod"}`))

	// Only PORT needs a value because the override replaces MODE.
	p := provider.NewExpand(provider.NewJSONMerge(base, prod), func(name string) (string, bool) {
		return "8080", name == "PORT"
	})
	cfg, err := confstore.Load[AppConf](p, codec.StrictJsonCodec())
	if err != nil {
		fmt.Println("load:", err)
		return
	}
	fmt.Printf("%+v\n", *cfg)
	// Output: {Addr:localhost:8080 Mode:prod}
}

func ExampleOpen() {
	p := reader.NewBytes([]byte(`{"db":{"port":5432},"app":{"mode":"prod"}}`))
	doc, err := confstore.Open(p, codec.StrictJsonCodec())
	if err != nil {
		fmt.Println(err)
		return
	}
	app, err := confstore.Get[AppConf](doc, "app")
	if err != nil {
		fmt.Println(err)
		return
	}
	port, err := confstore.Get[int](doc, "db", "port")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(app.Mode, *port)
	// Output: prod 5432
}

func ExampleGet() {
	p := reader.NewBytes([]byte(`{"db":{"replica":null,"host":"db.internal"}}`))
	doc, err := confstore.Open(p, codec.StrictJsonCodec())
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, key := range []string{"host", "replica", "backup"} {
		value, err := confstore.Get[*string](doc, "db", key)
		switch {
		case errors.Is(err, confstore.ErrPathNotFound):
			fmt.Println(key, "missing")
		case err != nil:
			fmt.Println(err)
			return
		case *value == nil:
			fmt.Println(key, "null")
		default:
			fmt.Println(key, **value)
		}
	}
	// Output:
	// host db.internal
	// replica null
	// backup missing
}
