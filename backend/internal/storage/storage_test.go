package storage

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestDisk(t *testing.T) {
	d, err := NewDisk(t.TempDir() + "/uploads")
	if err != nil {
		t.Fatal(err)
	}

	n, err := d.Save("abc123.jpg", strings.NewReader("hello"), 10)
	if err != nil || n != 5 {
		t.Fatalf("Save = %d, %v", n, err)
	}
	f, err := d.Open("abc123.jpg")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(f)
	f.Close()
	if string(got) != "hello" {
		t.Errorf("read %q", got)
	}

	t.Run("too large leaves nothing behind", func(t *testing.T) {
		if _, err := d.Save("big1.mp4", strings.NewReader("0123456789X"), 10); !errors.Is(err, ErrTooLarge) {
			t.Errorf("err = %v, want ErrTooLarge", err)
		}
		if _, err := d.Open("big1.mp4"); !errors.Is(err, ErrNotFound) {
			t.Errorf("oversized file was kept: %v", err)
		}
		entries, _ := os.ReadDir(d.Dir)
		if len(entries) != 1 {
			t.Errorf("temp files left: %v", entries)
		}
	})

	t.Run("keys cannot escape the directory", func(t *testing.T) {
		for _, key := range []string{"../secret.txt", "a/b.jpg", ".hidden", "ABC.jpg", ""} {
			if _, err := d.Open(key); !errors.Is(err, ErrNotFound) {
				t.Errorf("Open(%q) = %v", key, err)
			}
			if _, err := d.Save(key, strings.NewReader("x"), 10); err == nil {
				t.Errorf("Save(%q) succeeded", key)
			}
		}
	})

	t.Run("delete is idempotent", func(t *testing.T) {
		if err := d.Delete("abc123.jpg"); err != nil {
			t.Fatal(err)
		}
		if err := d.Delete("abc123.jpg"); err != nil {
			t.Errorf("second delete: %v", err)
		}
		if _, err := d.Open("abc123.jpg"); !errors.Is(err, ErrNotFound) {
			t.Errorf("still there: %v", err)
		}
	})
}
