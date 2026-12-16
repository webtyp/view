package view

// ServerConnection says whether the server answers right now: the signed-in user's notices stream is open. A layout shows
// «Reconnecting to the server…» while it is down. appkit gives one from the notices stream; nil when nobody is signed in.
//
//	if s.ServerConnection != nil && !s.ServerConnection.IsConnected() { /* show the notice */ }
type ServerConnection interface {
	IsConnected() bool
	OnConnectionChange(fn func(connected bool)) // fn runs only when IsConnected changes, from a JavaScript event: never block in it
}
