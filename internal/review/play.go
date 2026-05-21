package review

import (
	"fmt"
	"os/exec"
	"runtime"
)

// PlayAudio plays the given local file using a platform-appropriate player.
// It is best-effort: on Linux we try mpg123 → afplay → ffplay in order, and
// surface a useful error if none are available.
func PlayAudio(localFilePath string) error {
	resolvedCommand, resolveErr := resolveAudioCommand(localFilePath)
	if resolveErr != nil {
		return resolveErr
	}

	if startErr := resolvedCommand.Start(); startErr != nil {
		return fmt.Errorf("start audio player: %w", startErr)
	}

	// Detach so the CLI returns immediately — the user is talking to the
	// skill in a separate process and doesn't need us blocking on playback.
	go func() {
		_ = resolvedCommand.Wait()
	}()

	return nil
}

func resolveAudioCommand(localFilePath string) (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("afplay", localFilePath), nil
	case "windows":
		// `start` is a cmd builtin, not a binary; spawn cmd to invoke it.
		return exec.Command("cmd", "/C", "start", "", localFilePath), nil
	default:
		for _, candidatePlayer := range []string{"mpg123", "ffplay", "afplay", "aplay", "paplay"} {
			if _, lookupErr := exec.LookPath(candidatePlayer); lookupErr == nil {
				if candidatePlayer == "ffplay" {
					return exec.Command(candidatePlayer, "-nodisp", "-autoexit", "-loglevel", "quiet", localFilePath), nil
				}
				return exec.Command(candidatePlayer, localFilePath), nil
			}
		}
		return nil, fmt.Errorf("no audio player found on PATH (tried mpg123, ffplay, aplay, paplay)")
	}
}
