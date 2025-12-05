package structures

// ShotStructure defines the directory structure for a shot
var ShotStructure = []string{
	// Plates directories
	"plates/source",  // original plates, untouched
	"plates/working", // retimed, resized, proxies
	"plates/matchmove",

	// Reference material - director references, boards, previs frames
	"ref",

	// Work directories - artist workfiles
	"work/matchmove",
	"work/layout",
	"work/anim",
	"work/fx",
	"work/cloth",
	"work/crowd",
	"work/lighting",
	"work/comp",

	// Publish directories - pipeline-readable versions
	"publish/camera/v001",
	"publish/anim/v001",
	"publish/fx/v001",
	"publish/lighting/v001",
	"publish/comp/v001",

	// Render directories
	"renders/anim",
	"renders/fx",
	"renders/lighting",
	"renders/comp",

	// Notes
	"notes",
}
