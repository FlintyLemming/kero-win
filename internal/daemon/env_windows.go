package daemon

import (
	"errors"

	"golang.org/x/sys/windows"
)

// freshWindowsEnvironment builds a fresh environment block for the current
// user from the Windows registry (Machine, User, and Volatile Environment) via
// CreateEnvironmentBlock(token, false), without inheriting this process's
// potentially stale PEB environment.
//
// OpenProcessToken must request TOKEN_QUERY|TOKEN_DUPLICATE. Using
// GetCurrentProcessToken or OpenCurrentProcessToken (TOKEN_QUERY only) causes
// CreateEnvironmentBlock to succeed while silently omitting USERNAME and
// USERDOMAIN.
func freshWindowsEnvironment() ([]string, error) {
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY|windows.TOKEN_DUPLICATE, &tok); err != nil {
		return nil, err
	}
	defer tok.Close()
	env, err := tok.Environ(false)
	if err != nil {
		return nil, err
	}
	if len(env) == 0 {
		return nil, errors.New("pty: empty Windows environment block")
	}
	return env, nil
}

// baseEnvironment returns the fresh OS environment for a new pane, falling back
// to the current process's environment if the user token environment cannot be
// constructed.
func baseEnvironment() []string {
	return resolveBaseEnvironment(freshWindowsEnvironment)
}

// lookPathFresh resolves a bare executable name against the fresh Windows PATH.
func lookPathFresh(name string) (string, bool) {
	resolved := resolveExecutable(name, baseEnvironment())
	return resolved, resolved != name
}
