package icon

import (
	"context"
	"strings"
	"testing"
)

func TestDefinitionPreservesIconAPI(t *testing.T) {
	const house Definition = `<path d="M3 12l9-9 9 9"/>`

	var output strings.Builder
	if err := house.Class("size-4").Component().Render(context.Background(), &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `class="size-4"`) {
		t.Errorf("missing class attribute: %s", output.String())
	}
}
