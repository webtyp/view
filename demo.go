package view

import (
	"webtyp.com/country"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/document"
	"webtyp.com/events"
	"webtyp.com/lang"
	"webtyp.com/model"
)

// Errors of a demo that lacks something it needs. They are constants, not fmt.Err variables: only the development
// demo uses them, and a constant nobody uses adds nothing to an app's binary (langc still extracts model.Invalid).
const (
	ErrDemoNoLabel    model.Invalid = "a demo needs a page name"
	ErrDemoNoTimezone model.Invalid = "set the time zone so the demo can show dates"
	ErrDemoNoModules  model.Invalid = "give the demo its module, or every screen fails"
	ErrDemoNoScreens  model.Invalid = "add the screens of the module to the demo"
	ErrDemoNoCases    model.Invalid = "say who uses the demo: add a case"
	ErrDemoCaseNoName model.Invalid = "name every case, so the menu can offer it"
)

// Demo is a module's runnable demo: the module built on storage/mem with its seed data, and its screens.
// The module returns it from seed.Demo(); the webtyp daemon draws it with the chassis. The module never imports layout.
//
//	return view.Demo{Label: ui.DefaultLabel, Timezone: "UTC", Cases: []view.DemoCase{{ActingAs: "u1"}},
//		Modules: []crud.Module{mod}, Migrations: []ddl.Step{{Name: chatroom.ModelName, Run: migrate.Migrate}},
//		Screens: func(d view.BrowserDeps) []view.Screen { return ui.Screens(d.Caller, d.Zone) }}, nil
type Demo struct {
	Label      string                       // required: the chassis titles the page "<Label> — demo"
	Timezone   string                       // required: IANA zone given to the screens as BrowserDeps.Zone
	Cases      []DemoCase                   // required: who uses the demo; the first opens, the person's menu switches
	Modules    []crud.Module                // required: the operations the screens call
	Migrations []ddl.Step                   // tables shown in «Database»; nil = no diagram
	Screens    func(d BrowserDeps) []Screen // required
	// Events receives what Modules announce when a record is saved, as the app's broker does; nil = nobody listens. A
	// module that reacts to changes subscribes to the same broker in seed.Demo.
	//
	//	broker := &inprocess.Broker{}
	//	mod.WatchPublicModules(broker)
	//	return view.Demo{Events: broker, …}
	Events    events.Publisher
	Countries country.Catalog // given to the screens as BrowserDeps.Countries; zero when the module needs none
	// DocumentEngines draw the printable documents the screens show (BrowserDeps.Documents), as the app's
	// Browser.DocumentEngines: the demo plays the app. nil when the module prints nothing.
	//
	//	DocumentEngines: []document.Engine{pdffrontend.NewEngine()}
	DocumentEngines []document.Engine
	// Letterhead is the made-up organisation design the demo's documents carry (logo, unit, footer).
	Letterhead document.Letterhead
}

// Validate reports the first missing required field.
func (d Demo) Validate() error {
	switch {
	case d.Label == "":
		return ErrDemoNoLabel
	case d.Timezone == "":
		return ErrDemoNoTimezone
	case len(d.Modules) == 0:
		return ErrDemoNoModules
	case d.Screens == nil:
		return ErrDemoNoScreens
	case len(d.Cases) == 0:
		return ErrDemoNoCases
	}
	if len(d.Cases) > 1 {
		for _, c := range d.Cases {
			if c.Name == "" {
				return ErrDemoCaseNoName
			}
		}
	}
	return nil
}

// DemoCase is one person using the demo at one place: Name is what the person's menu offers (needed only when there
// are several cases), ActingAs the user id operations see in crud.CurrentUser ("" = signed out), Devices the equipment
// the browser simulates when the computer has none.
//
//	view.DemoCase{Name: "Gastroscopy room", ActingAs: "doc-luis", Devices: view.DemoDevices{SimulatesCamera: true, SimulatesJoystick: true}}
type DemoCase struct {
	Name     lang.Text
	ActingAs string
	Devices  DemoDevices
}

// DemoDevices is the equipment a case simulates in the browser, so the case works on any computer. A real device,
// when connected, is used instead.
//
//	view.DemoDevices{SimulatesCamera: true}
type DemoDevices struct {
	// SimulatesCamera: with no camera on the computer, the browser gets a moving test picture as its camera.
	SimulatesCamera bool
	// SimulatesJoystick: the J key presses a simulated joystick's button.
	SimulatesJoystick bool
}
