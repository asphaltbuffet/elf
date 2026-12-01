//go:build unix

package runners

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

// setProcessGroup places the command in its own process group so that
// signalGroup can later terminate the whole tree (the leader plus any children
// a wrapper runner forks).
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// signalGroup sends sig to the entire process group led by pid (started with
// SysProcAttr.Setpgid). Signaling the group (negative pid) reaches a wrapper's
// forked children, not just the leader. An already-dead group is normalized to
// [os.ErrProcessDone] (see normalizeKillErr) so callers can treat it as a
// benign no-op.
func signalGroup(pid int, sig syscall.Signal) error {
	return normalizeKillErr(syscall.Kill(-pid, sig), runtime.GOOS)
}

// normalizeKillErr maps "the group is already dead" kill(2) errors to
// [os.ErrProcessDone]. [syscall.ESRCH] means that on every unix. Darwin
// additionally returns [syscall.EPERM] when signaling a process group whose
// members are all zombies (exited but not yet reaped) — e.g. SIGKILL racing the
// reaper after SIGTERM already took the leader down. We only signal groups we
// spawned ourselves, so on darwin EPERM cannot be a genuine permission error.
// Elsewhere EPERM is passed through: on Linux it can be real (setuid child).
func normalizeKillErr(err error, goos string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, syscall.ESRCH):
		return os.ErrProcessDone
	case goos == "darwin" && errors.Is(err, syscall.EPERM):
		return os.ErrProcessDone
	default:
		return err
	}
}
