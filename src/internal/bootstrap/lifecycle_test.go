package bootstrap

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestLifecycle_CloseAll_LIFOAndErrorAggregation(t *testing.T) {
	t.Parallel()

	lc := NewLifecycle()
	var order []string

	errA := errors.New("close a failed")
	errC := errors.New("close c failed")

	lc.Register("nil-closer", nil)
	lc.Register("a", func(context.Context) error {
		order = append(order, "a")
		return errA
	})
	lc.Register("b", func(context.Context) error {
		order = append(order, "b")
		return nil
	})
	lc.Register("c", func(context.Context) error {
		order = append(order, "c")
		return errC
	})

	err := lc.CloseAll(context.Background())
	if !errors.Is(err, errA) || !errors.Is(err, errC) {
		t.Fatalf("expected joined errors containing errA and errC, got %v", err)
	}
	wantOrder := []string{"c", "b", "a"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("close order = %v, want %v", order, wantOrder)
	}

	if err := lc.CloseAll(context.Background()); err != nil {
		t.Fatalf("second CloseAll should be no-op, got %v", err)
	}
}
