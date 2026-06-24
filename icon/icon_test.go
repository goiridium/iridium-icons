package icon_test

import (
	"testing"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

func BeforeEach() {
	icons.Angry = icon.NewIcon(icons.AngryComponent)
}

func TestIconsSettingChanged(t *testing.T) {
	BeforeEach()
	i := icons.Angry
	if i.Height != "16" && i.Width != "16" {
		t.Errorf(`i.Height != "16"  && i.Width != "16"`)
	}
	if changed := i.Size("xl"); changed.Height != "48" || changed.Width != "48" {
		t.Errorf(`changed icon size = %sx%s, want 48x48`, changed.Width, changed.Height)
	}
}

func TestIconsCopy(t *testing.T) {
	BeforeEach()

	i1 := icons.Angry.Copy().Size("xl")
	i2 := icons.Angry

	if i1.Height != "48" || i1.Width != "48" {
		t.Errorf(`i1 size = %sx%s, want 48x48`, i1.Width, i1.Height)
	}
	if i2.Height == "32" && i2.Width == "32" {
		t.Errorf(`i2.Height == "32"  && i2.Width == "32"`)
	}
}

func TestIconCopyAfterGlobalChange(t *testing.T) {
	BeforeEach()

	i1 := icons.Angry.Size("xl")
	i2 := icons.Angry

	if i1.Height != "48" || i1.Width != "48" {
		t.Errorf(`i1 size = %sx%s, want 48x48`, i1.Width, i1.Height)
	}
	if i2.Height != "16" || i2.Width != "16" {
		t.Errorf(`i2 size = %sx%s, want 16x16`, i2.Width, i2.Height)
	}
}
