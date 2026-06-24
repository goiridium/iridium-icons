package icon

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestNewRendersAndEscapesAttributes(t *testing.T) {
	component := New(`<path d="M1 2"/>`).Class(`button" onclick="bad`).Component()
	var output strings.Builder
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatal(err)
	}
	rendered := output.String()
	if !strings.Contains(rendered, `<path d="M1 2"/>`) {
		t.Errorf("missing SVG fragment: %s", rendered)
	}
	if strings.Contains(rendered, ` onclick="bad`) {
		t.Errorf("attribute value was not escaped: %s", rendered)
	}
}

func TestNewRendersTemplAttributes(t *testing.T) {
	component := New(`<circle/>`).Attributes(templ.Attributes{"aria-hidden": "true"}).Component()
	var output strings.Builder
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), ` aria-hidden="true"`) {
		t.Errorf("missing attributes: %s", output.String())
	}
}
