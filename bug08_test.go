package hashlane_test

import (
	"context"
	"strings"
	"testing"
)

func TestBug08_StatsAfterDelete(t *testing.T) {
	e := newEngine(t)
	if err := e.PutString(context.Background(), "x", "1"); err != nil {
		t.Fatal(err)
	}
	if err := e.Delete("x"); err != nil {
		t.Fatal(err)
	}
	st := e.Stats()
	if st.Size != 0 {
		t.Fatalf("stats size=%d want 0", st.Size)
	}
	d := e.Describe()
	if strings.Contains(d, "size=1") {
		t.Fatalf("stale describe: %s", d)
	}
}
