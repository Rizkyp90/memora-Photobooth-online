package storage

import (
	"bytes"
	"context"
	"io"
	"testing"
)

func TestLocalRoundTripAndTraversal(t *testing.T) {
	s := NewLocal(t.TempDir())
	ctx := context.Background()
	key := "backdrop/0123456789abcdef0123456789abcdef.png"
	if err := s.Put(ctx, key, bytes.NewReader([]byte("hi"))); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(ctx, key, bytes.NewReader([]byte("again"))); err == nil {
		t.Fatal("overwriting an existing key must fail")
	}
	rc, err := s.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	rc.Close()
	if string(b) != "hi" {
		t.Fatalf("got %q", b)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, key); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	for _, bad := range []string{"../etc/passwd", "/etc/passwd", "backdrop/../../x.png", "backdrop/abc.png", "backdrop/0123456789abcdef0123456789abcdef.png/../x", ".hidden/0123456789abcdef0123456789abcdef.png"} {
		if err := s.Put(ctx, bad, bytes.NewReader(nil)); err == nil {
			t.Errorf("key %q should be rejected", bad)
		}
	}
}
