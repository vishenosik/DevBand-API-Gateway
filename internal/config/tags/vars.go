package tags

const unset = "not configured"

// Build flags variables
var (
	ServiceName string = unset
	BuildDate   string = unset
	GitBranch   string = unset
	GitCommit   string = unset
	GoVersion   string = unset
	Env         string = "production"
)
