package cli

// What an experimental tool's answer is worth. Its MCP description and its
// command's help both say it, so an agent on either surface knows. A tool
// leaves this list once real projects have borne its answers out.
const (
	mapCheckLimits = "Experimental: an error is a brush cod2map can stop on, not one it always stops on (it has compiled a map " +
		"with an open brush). The compile decides."
	mapBoundsLimits = "Experimental: the walk is worked out from the file, and was compared with the game on one small test map only. " +
		"Go to an opening in game before changing the map for it; no opening found is no proof the map is closed."
	mapNavmeshLimits = "Experimental: compared with the game on two maps only. Look at a place in Radiant or in game before changing the " +
		"map for it; nothing found is no proof zombies get everywhere."
	aiCheckLimits = "Experimental: its rules are the ones Treyarch's own files keep, and none was tried on a link that fails. The link " +
		"decides, and an AI with no error can still misbehave in game."
)
