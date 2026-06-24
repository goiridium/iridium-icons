package icon

import (
	"github.com/a-h/templ"
)

// Definition is immutable SVG data. Declaring icons as constants lets Go omit unused icons.
type Definition string

func (definition Definition) Icon() *Icon {
	return New(string(definition))
}

func (definition Definition) Component() templ.Component {
	return definition.Icon().Component()
}

func (definition Definition) Attributes(attributes templ.Attributes) *Icon {
	return definition.Icon().Attributes(attributes)
}

func (definition Definition) Size(size string) *Icon {
	return definition.Icon().Size(size)
}

func (definition Definition) Stroke(stroke string) *Icon {
	return definition.Icon().Stroke(stroke)
}

func (definition Definition) StrokeWidth(width string) *Icon {
	return definition.Icon().StrokeWidth(width)
}

func (definition Definition) Class(className string) *Icon {
	return definition.Icon().Class(className)
}
