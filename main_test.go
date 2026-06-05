package main

import "testing"

func TestBeautifyNumber(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{999, "999"},
		{1000, "1.0K"},
		{15432, "15.4K"},
	}
	for _, c := range cases {
		got := beautifyNumber(c.in)
		if got != c.want {
			t.Fatalf("beautifyNumber(%d) = %q; want %q", c.in, got, c.want)
		}
	}
}
