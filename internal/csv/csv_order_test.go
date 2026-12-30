package csv

import (
	"testing"
)

type orderInner struct {
	Zebra string `json:"zebra"`
	Apple int    `json:"apple"`
}

type orderOuter struct {
	Name  string     `json:"name"`
	Kind  string     `json:"kind"`
	Inner orderInner `json:"inner"`
	API   string     `json:"apiVersion"`
}

func TestMarshalKeepsJSONFieldOrder(t *testing.T) {
	in := orderOuter{Name: "n", Kind: "k", Inner: orderInner{Zebra: "z", Apple: 1}, API: "v1"}
	want := "name,kind,inner.zebra,inner.apple,apiVersion" + "\n" +
		`"n","k","z",1,"v1"` + "\n"

	got, err := Marshal(in, ",", "\n")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("single object: got \n%q\n, want \n%q\n", got, want)
	}

	wantList := "name,kind,inner.zebra,inner.apple,apiVersion" + "\n" +
		`"n","k","z",1,"v1"` + "\n" +
		`"n","k","z",1,"v1"` + "\n"
	got, err = Marshal([]orderOuter{in, in}, ",", "\n")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantList {
		t.Errorf("list: got \n%q\n, want \n%q\n", got, wantList)
	}
}

func TestMarshalUnionsHeadersInFirstSeenOrder(t *testing.T) {
	in := []map[string]any{
		{"b": 1, "a": 2},
		{"c": 3, "a": 4},
	}
	// encoding/json sorts map keys, so each record is emitted in sorted key order.
	want := "a,b,c" + "\n" + "2,1," + "\n" + "4,,3" + "\n"
	got, err := Marshal(in, ",", "\n")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got \n%q\n, want \n%q\n", got, want)
	}
}
