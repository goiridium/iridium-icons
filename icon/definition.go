package icon

import (
	"github.com/a-h/templ"
)

// Definition is immutable SVG data. Declaring icons as constants lets Go omit unused icons.
type Definition string

func (definition Definition) Icon() *Icon {
	return New(string(definition))
}

func (definition Definition) Copy() *Icon {
	return definition.Icon()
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

func (definition Definition) GlobalSize(size Size) *Icon {
	return definition.Icon().GlobalSize(size)
}

func (definition Definition) GlobalStroke(stroke string) *Icon {
	return definition.Icon().GlobalStroke(stroke)
}

func (definition Definition) GlobalStrokeWidth(width string) *Icon {
	return definition.Icon().GlobalStrokeWidth(width)
}

func (definition Definition) GlobalAttributes(attributes templ.Attributes) *Icon {
	return definition.Icon().GlobalAttributes(attributes)
}

func (definition Definition) GlobalClass(className string) *Icon {
	return definition.Icon().GlobalClass(className)
}
