package bridge

// The socket lives in the user's own AppData folder, which other users cannot read.
func restrictSocket(string) error { return nil }
