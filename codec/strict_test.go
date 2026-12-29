package codec_test

import (
	"strings"
	"testing"

	"github.com/go-sphere/confstore/codec"
)

func TestStrictJsonCodec(t *testing.T) {
	type item struct{ Port int }
	type config struct {
		Items []item
		Mode  string
	}
	c := codec.StrictJsonCodec()
	cfg := config{Mode: "dev"}
	if err := c.Unmarshal([]byte("{\"Items\":[{\"Port\":1},{\"Port\":2}]} \n"), &cfg); err != nil {
		t.Fatal(err)
	}
	data, err := c.Marshal(cfg)
	if err != nil || string(data) != `{"Items":[{"Port":1},{"Port":2}],"Mode":"dev"}` {
		t.Fatalf("round trip = %s, %v", data, err)
	}

	for _, tc := range []struct{ name, input, key string }{
		{"unknown field", `{"Items":[{"Prt":1}]}`, "Prt"},
		{"duplicate key", `{"Items":[{"Port":1,"\u0050ort":2}]}`, "Port"},
		{"second value", `{} null`, ""},
		{"trailing garbage", `{} x`, ""},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := c.Unmarshal([]byte(tc.input), new(config))
			if err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("Unmarshal(%q) = %v, want error containing %q", tc.input, err, tc.key)
			}
		})
	}
	if err := codec.JsonCodec().Unmarshal([]byte(`{"Prt":1,"Prt":2}`), new(config)); err != nil {
		t.Fatalf("JsonCodec should remain permissive: %v", err)
	}
}
