package view

import (
	"webtyp.com/document"
	"webtyp.com/lang"
	"webtyp.com/model"
)

// PrintableRecord is a record that describes its own printable document: a visit its prescription, a procedure report
// (a child, model.Field.OneRowPerParent) the report. Each record prints one document; a document that needs data the
// record does not have is a child entity of its own, printable in turn. The renderer adds a tile named DocumentName
// beside the record's files and redraws the document in the viewer after each change, with the app's engines and
// letterhead (BrowserDeps.Documents).
//
// parent is the record a child row belongs to, nil for the record on screen itself; photos are the paths of the
// record's pictures, in the order they were taken: the renderer sends their bytes along (document.Doc.Files), the
// record only names them. A nil document draws nothing.
//
//	func (r *EndoscopyReport) DocumentName() lang.Text { return textReport }
//	func (r *EndoscopyReport) Document(parent model.Model, photos []string) *document.Doc { … }
type PrintableRecord interface {
	DocumentName() lang.Text
	Document(parent model.Model, photos []string) *document.Doc
}
