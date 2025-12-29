package version

// Version is the semantic version of oculus
const Version = "0.1.0-dev"

// BuildTime is set during build via -ldflags
var BuildTime = "unknown"

// GitCommit is set during build via -ldflags
var GitCommit = "unknown"
