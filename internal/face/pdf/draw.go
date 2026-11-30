package pdf

import (
	"context"
	"embed"
	"fmt"

	"github.com/vrppaul/paranin/internal/typst"
)

// The CV's template, embedded, which Typst compiles beside the design's tokens
//
//go:embed cv.typ
var templateFiles embed.FS

// The file of the template Typst starts from
const templateFile = "cv.typ"

// Draw prints a CV's facts with Typst, as a PDF.
func Draw(ctx context.Context, program typst.Program, facts Facts) ([]byte, error) {
	template := typst.Template{Files: templateFiles, Main: templateFile}
	printed, err := program.Compile(ctx, template, typst.Inputs{Facts: facts, Values: nil}, typst.PDF{})
	if err != nil {
		return nil, fmt.Errorf("print the CV of %q: %w", facts.Name, err)
	}
	return printed, nil
}
