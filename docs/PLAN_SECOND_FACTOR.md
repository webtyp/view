> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina por tu cuenta: cuando `gotest` pase y la documentación esté al día, haz commit, push y abre el PR sin preguntar. Si te bloqueas 30 minutos, abre el PR indicando qué falla.

# Plan: `view.SecondFactor` para verificación y registro de segundo factor en pantalla (D7)

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Búsqueda en el ecosistema
- `grep -rn "SecondFactor\|EntryScreen" ~/Dev/Project/webtyp/view ~/Dev/Project/webtyp/layout ~/Dev/Project/webtyp/auth`: `view.EntryScreen` y `view.Entry` (`view/browser.go:60-69`) modelan las pantallas de ingreso; no existe un contrato equivalente para pedir o registrar el segundo factor dentro de una sesión ya abierta.
- Decisión: **extender** `webtyp/view` con `SecondFactor` y exponerlo en `view.BrowserDeps` y `view.Session`.

## Puerta de diseño API (`api-design`)
1. **Arte previo:**
   - GitHub Sudo Mode: <https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/sudo-mode>
   - RFC 9470 Step-Up Challenge: <https://datatracker.ietf.org/doc/html/rfc9470>
   - Passkeys.dev Bootstrapping: <https://www.passkeys.dev/docs/use-cases/bootstrapping/>
   Igual que ellos, la aplicación no conoce el mecanismo concreto (passkey); recibe un contrato neutro para pedir o registrar el segundo factor cuando el servidor responde 401 MFA.
2. **Prueba del nombre para novatos:** `SecondFactor` (qué es: la acción del segundo factor) en `BrowserDeps.SecondFactor` y `Session.SecondFactor`. Evita la jerga `StepUp`. Métodos `Verify(done func(error))` y `Enroll(code string, done func(error))`.
3. **Libro de complejidad:**
   - Conceptos nuevos: +1 (`view.SecondFactor`) / −0
   - Archivos a tocar: +2 (`view/browser.go`, `view/session.go`) / −0
   - Líneas en consumidor: +1 (`d.SecondFactor`) / −0
   - Formas de hacer lo mismo: +0 / −0
4. **Dónde pertenece:** en `webtyp/view` (`BrowserDeps` y `Session`), porque `layout` y `access/ui` solo importan `view`, nunca `auth/passkey`.
5. **Qué borra este cambio:** capacidad nueva; no duplica rutas existentes.

## APIs usadas
- `view.BrowserDeps` (`view/browser.go:23`)
- `view.Session` (`view/session.go:12`)

## Etapas

### Etapa 1 — Contrato `view.SecondFactor`
Archivos: `view/browser.go`, `view/session.go`.
Agregar en `view/browser.go`:
```go
// SecondFactor verifies or enrolls a second factor for the active session without naming the mode (e.g. passkey).
type SecondFactor interface {
	Verify(done func(err error))
	Enroll(invitationCode string, done func(err error))
}
```
Agregar el campo `SecondFactor SecondFactor` en `view.BrowserDeps` (`view/browser.go:44`) y en `view.Session` (`view/session.go:25`).

### Etapa 2 — Prueba de contrato y documentación
Archivos: `tests/second_factor_test.go`, `docs/TESTS.md`, `README.md`, `docs/ARCHITECTURE.md`.
- Agregar `TestSecondFactor_ZeroValueIsNil` verificando que el valor cero de `BrowserDeps` y `Session` tiene `SecondFactor == nil` (cerrado por defecto).
- Actualizar `docs/TESTS.md` con `| [TestSecondFactor_ZeroValueIsNil](../tests/second_factor_test.go) | SecondFactor ZeroValueIsNil |`.
- Actualizar `README.md` y `docs/ARCHITECTURE.md` documentando `BrowserDeps.SecondFactor`.

## Verificación de entrega
- `gotest` en verde.
- `grep -rn "TODO\|FIXME\|Deprecated" --include='*.go' .` sin hallazgos nuevos.
