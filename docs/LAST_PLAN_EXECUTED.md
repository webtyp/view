---
PLAN: "feat: view.Demo.Cases — named demo cases (who acts, which devices) switched from the person's menu"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, commit, push and open the pull request. Never ask whether to
> proceed or finalize — nobody answers, and a session that waits ends without your work.

# Plan: demo cases (FICHA_CLINICA D23)

**Status: executed locally (owner answered P4 = A, P5 = A in
[FICHA_CLINICA_DOCUMENTOS_MASTER_PLAN](https://github.com/veltylabs/mjosefa-cms/blob/main/docs/FICHA_CLINICA_DOCUMENTOS_MASTER_PLAN.md)).**

A module's demo today shows one person (`view.Demo.ActingAs`). A clinical module is used by different people at
different places: a general practitioner, the gastroscopy room (camera + joystick), reception. The owner decided
(D23) that a demo declares **named cases** and the person's menu of the demo switches between them with one click.

## Ecosystem search

- `grep -rn "ActingAs" webtyp veltylabs`: `view.Demo.ActingAs` (one user per demo, 20 seeds set it),
  `crud.LoopbackActingAs` (the loopback caller that makes operations see that user), `layout/app/demo.go` (reads it
  twice). **Extend** `view.Demo`: the case replaces the field; `crud.LoopbackActingAs` is reused unchanged.
- `grep -rli "scenario\|fixture\|persona\|DemoCase" webtyp veltylabs --include=*.go`: no named-case concept exists;
  `apptest.Given` sets up a full app per story (real sign-in), a different layer. **New**: `view.DemoCase`.
- Person's menu rows: `components/usermenu` (`Preferences` row, `Actions`); the case switcher is one more
  preference-like row, built by `layout/app/demo.go` — no new component unless the prospecto
  (`mjosefa-cms/docs/img/prueba-equipos.png`, menu A) is approved for every row.

## Design gate

### 1. Prior art (read in this session)

| Framework | What it does | Link |
|---|---|---|
| Playwright projects | `projects: [{ name, use: { ...devices['Pixel 5'], storageState } }]`: each named project fixes the emulated device and the signed-in user; `--project=<name>` picks one, all run by default | https://playwright.dev/docs/test-projects, https://playwright.dev/docs/auth |
| Storybook stories | named exports of one file are the cases of one component; the sidebar lists them by `name`, the URL keeps the chosen one; toolbar globals switch a cross-cutting value | https://storybook.js.org/docs/writing-stories |
| django-hijack | a button in the UI switches the user the app acts as, without credentials | https://django-hijack.readthedocs.io/en/stable/ |

Shared standard: **a list of named cases, each fixing who acts and on what device; one is chosen from the UI or
the command line; the URL remembers it.** This ecosystem follows it. Difference: the demo runs in the browser with
the module's own seed, so switching a case reloads the page (`?case=<n>`) and the seed is built again — no state
leaks from one case to another (Storybook remounts the story for the same reason).

### 2. Names (novice test)

- `view.DemoCase` — «a case of the demo». `Name lang.Text` — what the menu shows («Box de gastroscopía»).
- `ActingAs string` — kept from today: «acting as user u1».
- `Devices DemoDevices{SimulatesCamera, SimulatesJoystick bool}` — «the case simulates a camera»: the browser gets
  a moving test picture as its camera (`media/frontend.SimulateCamera`) and the J key presses a joystick button
  (`gamepad/frontend.SimulateJoystick`) when the computer has none; a real device is used when connected.
- `Demo.Cases []DemoCase` — the first one opens.

```go
return view.Demo{Label: ui.DefaultLabel, Timezone: "America/Santiago", Modules: mods, Screens: ui.Screens,
	Cases: []view.DemoCase{
		{Name: "General practice", ActingAs: "doc-ana"},
		{Name: "Gastroscopy room", ActingAs: "doc-luis",
			Devices: view.DemoDevices{SimulatesCamera: true, SimulatesJoystick: true}},
		{Name: "Reception", ActingAs: "rec-marta"},
	}}
```

### 3. Complexity ledger

```
Concepts the developer must learn   +1 (DemoCase) / −0
Files they must touch to do X       +0 (seed/demo.go, as today) / −0
Lines at the call site              +1 per case / −1 (ActingAs line)
Ways to do the same thing           0  (Demo.ActingAs is deleted: one case is the old single user)
```

### 4. Where it belongs

`view` (the `Demo` contract, isomorphic, no new import), `layout/app/demo.go` (reads `?case`, builds the loopback
with that case's `ActingAs`, adds the switcher to the person's menu). A module reads the acting user as today
(`crud.CurrentUser`); its seed fakes answer per user id (clinical_encounter: `StaffByUser("rec-marta")` → not a
doctor). Coupling: no module learns about cases; DRY: one switcher in `layout/app` for every demo; zero debt: the
single-user field dies in the same change.

### 5. What it deletes

`view.Demo.ActingAs` and its doc example; the 20 seeds move their value into `Cases: []view.DemoCase{{Name: …,
ActingAs: …}}` in the same wave.

## Resolved (owner)

- **P4 = A · Devices simulated in the browser** (`view.DemoDevices`, above).
- **P5 = A · a module test opens every case of its demo headless.** Deviation from the option's wording: the helper
  is `webtyp.com/layout/app/demotest.EveryCase(t, seed.Demo)`, not `apptest.EveryDemoCase`: `apptest` runs the whole
  app with real sign-in on the server, while a demo runs only in the browser (`layoutapp.Demo`), so the helper lives
  beside it. It sets `?case=N`, runs the demo and fails with the reason the page shows when a case does not open.

## Stages (done)

| # | Repo | Change |
|---|---|---|
| 1 | view | `Demo.ActingAs` → `Demo.Cases []DemoCase`; `ErrDemoNoCases`, `ErrDemoCaseNoName` |
| 2 | media, gamepad | `SimulateCamera`, `SimulateJoystick` (and `Stream.VideoSize`, `AttachTo` mutes a silent stream) |
| 3 | components | `usermenu.Row`, `modaldialog.FillsScreen`, `peripheralcheck`, photocapture `CameraChanged`/`JoystickChanged` |
| 4 | layout | `platformd.Platform.UserRows`; `layout/app/demo.go` reads `?case`, simulates the case's devices, lists the cases; «Peripherals» row; `app/demotest` |
| 5 | 20 seeds | `ActingAs: x` → `Cases: []view.DemoCase{{ActingAs: x}}`, each with its demo test |
