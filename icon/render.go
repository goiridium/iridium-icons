package icon

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// New creates an icon backed by a small SVG fragment instead of generated template code.
func New(svg string) *Icon {
	return NewIcon(func(i *Icon) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, writer io.Writer) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			_, err := io.WriteString(writer, `<svg xmlns="http://www.w3.org/2000/svg" width="`+
				templ.EscapeString(i.Width)+`" height="`+templ.EscapeString(i.Height)+`" viewBox="`+
				templ.EscapeString(i.ViewBox)+`" fill="`+templ.EscapeString(i.Fill)+`" stroke="`+
				templ.EscapeString(i.StrokeStr)+`" stroke-width="`+templ.EscapeString(i.StrokeWidthStr)+
				`" stroke-linecap="`+templ.EscapeString(i.StrokeLineCap)+`" stroke-linejoin="`+
				templ.EscapeString(i.StrokeLineJoin)+`"`)
			if err != nil {
				return err
			}
			if err := templ.RenderAttributes(ctx, writer, i.AttributesMap); err != nil {
				return err
			}
			_, err = io.WriteString(writer, `>`+svg+`</svg>`)
			return err
		})
	})
}
