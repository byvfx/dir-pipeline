package structures

// AssetStructure defines the directory structure for an asset
var AssetStructure = []string{
	// Work directories - artist workfiles (never published output)
	"work/model",
	"work/texture",
	"work/rig",
	"work/lookdev",

	// Publish directories - pipeline-readable versions only
	"publish/model/v001",
	"publish/texture/v001",
	"publish/rig/v001",
	"publish/lookdev/v001",

	// Reference material for asset team
	"ref",

	// Per-asset notes, PDFs, spreadsheets
	"notes",
}
