package main

import (
	"reflect"
	"testing"
)

func TestSplitColumns(t *testing.T) {
	if got, want := splitColumns(" id, zip,,"), []string{"id", "zip"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := splitColumns(""); len(got) != 0 {
		t.Errorf("got %q, want none", got)
	}
}
