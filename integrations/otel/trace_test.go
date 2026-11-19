package coursetrace

import (
	"context"
	"testing"
)

func TestNested(t *testing.T) {
	spans, err := Nested(context.Background())
	if err != nil || len(spans) != 2 {
		t.Fatal(spans, err)
	}
	if spans[0].Parent.SpanID() != spans[1].SpanContext.SpanID() {
		t.Fatal("lost trace parent")
	}
}
