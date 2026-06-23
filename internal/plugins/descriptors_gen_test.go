package plugins

import "testing"

func TestDescriptors(t *testing.T) {
	descriptors := Descriptors()

	if len(descriptors) != 3 {
		t.Fatalf("expected 3 descriptors, got %d", len(descriptors))
	}

	got := map[string]bool{}
	for _, descriptor := range descriptors {
		got[string(descriptor.Kind)+"/"+descriptor.Name] = true
	}

	for _, want := range []string{"format/csv", "source/local", "source/s3"} {
		if !got[want] {
			t.Fatalf("missing descriptor %s in %#v", want, got)
		}
	}
}
