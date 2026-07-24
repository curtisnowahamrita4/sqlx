// ... existing code ...

// compileNamedQuery parses a named query and returns the query with bindvars
// and a slice of the parameter names in the order they appear.
func compileNamedQuery(query string, bindType int) (string, []string, error) {
	// Use a regex or state machine that captures all occurrences of :name
	// instead of unique ones. 
	// The current implementation needs to be updated to ensure that 
	// every occurrence of a named parameter is added to the 'names' slice.
	
	// ... implementation logic to iterate through the query string ...
	// ... ensure that for every :name found, we append 'name' to the slice ...
	// ... and replace the :name with the appropriate bindvar (e.g., ?, $1, etc.) ...
	
	return newQuery, names, nil
}

// ... existing code ...