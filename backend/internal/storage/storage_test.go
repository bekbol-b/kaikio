package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestDisk(t *testing.T) {
	ctx := context.Background()
	d := Disk{Dir: t.TempDir()}
	if err := d.Put(ctx, "photos/7/abc-1.jpg", strings.NewReader("jpeg")); err != nil {
		t.Fatal(err)
	}
	f, err := d.Open(ctx, "photos/7/abc-1.jpg")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if string(b) != "jpeg" {
		t.Fatalf("read %q", b)
	}
	if err := d.Delete(ctx, "photos/7/abc-1.jpg"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Open(ctx, "photos/7/abc-1.jpg"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("open after delete: %v", err)
	}
	if err := d.Delete(ctx, "photos/7/abc-1.jpg"); err != nil {
		t.Fatalf("deleting a missing file: %v", err)
	}

	for _, key := range []string{"../etc/passwd", "photos/../../x.jpg", "/abs.jpg", "Photos/A.jpg", "x", "a/.jpg"} {
		if err := d.Put(ctx, key, strings.NewReader("x")); !errors.Is(err, ErrBadKey) {
			t.Errorf("Put(%q) = %v, want ErrBadKey", key, err)
		}
		if _, err := d.Open(ctx, key); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Open(%q) = %v, want not exist", key, err)
		}
	}
}
