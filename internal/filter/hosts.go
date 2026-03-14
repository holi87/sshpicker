package filter

import (
	"strings"

	"github.com/grzegorzholak/sshpick/internal/model"
)

func HasPattern(alias string) bool {
	return strings.ContainsAny(alias, "*?!")
}

func SearchText(host model.Host) string {
	parts := []string{
		host.Alias,
		host.HostName,
		host.User,
		host.Port,
		host.IdentityFile,
		host.ProxyJump,
		host.SourcePath,
	}
	return strings.ToLower(strings.Join(parts, " "))
}
