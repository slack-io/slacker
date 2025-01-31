package slacker

// LinkDefinition structure contains definition of the job
type LinkDefinition struct {
	Domain      string
	Name        string
	Description string
	Middlewares []LinkMiddlewareHandler
	Handler     LinkHandler

	// HideHelp will hide this job definition from appearing in the `help` results.
	HideHelp bool
}

// newJob creates a new job object
func newLink(definition *LinkDefinition) *Link {
	return &Link{
		definition: definition,
	}
}

// Link structure contains the job's spec and handler
type Link struct {
	definition *LinkDefinition
}

// Definition returns the job's definition
func (c *Link) Definition() *LinkDefinition {
	return c.definition
}
