package rules

// MissingGlyph is raised by vet when Typst's PDF/A check says no font can draw a character.
var MissingGlyph = register("missing-glyph", Warning, "A character no font in reach can draw, so the PDF shows a boxed ?")
