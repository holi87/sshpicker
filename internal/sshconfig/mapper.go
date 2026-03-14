package sshconfig

import (
	"strings"

	"github.com/holi87/sshpicker/internal/filter"
	"github.com/holi87/sshpicker/internal/model"
)

type section struct {
	aliases      []string
	hostName     string
	user         string
	port         string
	identityFile string
	proxyJump    string
	sourcePath   string
}

func mapDirectivesToHosts(directives []directive) []model.Host {
	var (
		current *section
		hosts   []model.Host
		seen    = map[string]struct{}{}
	)

	flush := func() {
		if current == nil {
			return
		}

		for _, alias := range current.aliases {
			if filter.HasPattern(alias) {
				continue
			}
			if _, ok := seen[alias]; ok {
				continue
			}

			seen[alias] = struct{}{}
			hosts = append(hosts, model.Host{
				Alias:        alias,
				HostName:     current.hostName,
				User:         current.user,
				Port:         current.port,
				IdentityFile: current.identityFile,
				ProxyJump:    current.proxyJump,
				SourcePath:   current.sourcePath,
			})
		}
	}

	for _, entry := range directives {
		switch strings.ToLower(entry.key) {
		case "host":
			flush()
			current = &section{
				aliases:    strings.Fields(entry.value),
				sourcePath: entry.sourcePath,
			}
		case "hostname":
			if current != nil {
				current.hostName = entry.value
			}
		case "user":
			if current != nil {
				current.user = entry.value
			}
		case "port":
			if current != nil {
				current.port = entry.value
			}
		case "identityfile":
			if current != nil {
				current.identityFile = entry.value
			}
		case "proxyjump":
			if current != nil {
				current.proxyJump = entry.value
			}
		default:
		}
	}

	flush()

	return hosts
}
