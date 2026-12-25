package rules

// MissingGlyph is raised by vet when Typst's PDF/A check says no font can draw a character.
var MissingGlyph = register("missing-glyph", Warning, "A character no font in reach can draw, so the PDF shows a boxed ?")

// MissingFont is raised by vet for a font name nothing answers to.
var MissingFont = register("missing-font", Warning, "A font that is not in a fonts folder, in Typst or on the computer, so another font is used")
