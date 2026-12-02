package view

// ScreenWatcher is told which screen the person is looking at, each time it changes: an AI assistant puts it in the
// context of its next turn, and webtyp.com/webmcp registers that screen's agent tools. The chassis (layout/app)
// calls it; nothing else needs to know who listens. A screen that is not one of the app's (a developer tool) arrives
// with only its ID.
//
//	layoutapp.Tools{ScreenWatchers: []view.ScreenWatcher{agentTools, assistant}}
type ScreenWatcher interface {
	ScreenShown(s Screen)
}
