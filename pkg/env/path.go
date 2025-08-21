package env

import (
	"os"
	"path/filepath"
	"strings"
)

func GetSystemRoot() string {
	return os.Getenv("SYSTEMROOT")
}

func GetSystem32() string {
	return filepath.Join(GetSystemRoot(), "System32")
}

func GetWebm() string {
	return filepath.Join(GetSystemRoot(), "System32/Wbem")
}

func GetWindowsPowerShell() string {
	return filepath.Join(GetSystemRoot(), "System32/WindowsPowerShell/v1.0")
}

func GetOpenSSH() string {
	return filepath.Join(GetSystemRoot(), "System32/OpenSSH")
}

func GetNewEnv(env []string) []string {
	newEnv := []string{
		GetSystem32(),
		GetSystemRoot(),
		GetWebm(),
		GetWindowsPowerShell(),
		GetOpenSSH(),
	}
	newEnv = append(newEnv, env...)

	Env := os.Environ()
	for i, env := range Env {
		if strings.HasPrefix(env, "Path=") || strings.HasPrefix(env, "PATH=") {
			Env[i] = "Path=" + strings.Join(newEnv, ";")
		}
	}
	return Env
}
