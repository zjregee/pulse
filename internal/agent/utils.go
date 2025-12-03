package agent

import (
	"fmt"
	"strings"

	"github.com/zjregee/pulse/internal/utils"
)

func GenerateAgentID() string {
	return fmt.Sprintf("agent-%s", utils.GenerateUUID())
}

func ParseEnvVar(env string) (key, value string, ok bool) {
	idx := strings.IndexByte(env, '=')
	if idx == -1 {
		return "", "", false
	}
	return env[:idx], env[idx+1:], true
}
