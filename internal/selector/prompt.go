package selector

import (
	"errors"
	"io"
	"strings"

	"github.com/grzegorzholak/sshpick/internal/filter"
	"github.com/grzegorzholak/sshpick/internal/model"
	"github.com/manifoldco/promptui"
)

type HostSelector interface {
	Select(hosts []model.Host) (*model.Host, bool, error)
}

type PromptSelector struct {
	stdin  io.ReadCloser
	stdout io.WriteCloser
}

func NewPromptSelector(stdin io.ReadCloser, stdout io.WriteCloser) PromptSelector {
	return PromptSelector{stdin: stdin, stdout: stdout}
}

func (s PromptSelector) Select(hosts []model.Host) (*model.Host, bool, error) {
	if len(hosts) == 0 {
		return nil, false, nil
	}

	items := buildItems(hosts)
	prompt := promptui.Select{
		Label:             "Select SSH host",
		Items:             items,
		Size:              min(len(items), 12),
		StartInSearchMode: true,
		Searcher: func(input string, index int) bool {
			if index < 0 || index >= len(items) {
				return false
			}

			return matches(items[index], input)
		},
		Templates: &promptui.SelectTemplates{
			Label:    "{{ . }}",
			Active:   "▸ {{ .Primary | cyan }}{{ if .Secondary }}  {{ .Secondary }}{{ end }}",
			Inactive: "  {{ .Primary }}{{ if .Secondary }}  {{ .Secondary }}{{ end }}",
			Selected: "✔ {{ .Primary | green }}",
			Details: strings.TrimSpace(`
--------- Host Details ----------
Alias:        {{ .Host.Alias }}
HostName:     {{ if .Host.HostName }}{{ .Host.HostName }}{{ else }}-{{ end }}
User:         {{ if .Host.User }}{{ .Host.User }}{{ else }}-{{ end }}
Port:         {{ if .Host.Port }}{{ .Host.Port }}{{ else }}-{{ end }}
IdentityFile: {{ if .Host.IdentityFile }}{{ .Host.IdentityFile }}{{ else }}-{{ end }}
ProxyJump:    {{ if .Host.ProxyJump }}{{ .Host.ProxyJump }}{{ else }}-{{ end }}
Source:       {{ .Host.SourcePath }}
`),
		},
		Stdin:  s.stdin,
		Stdout: s.stdout,
	}

	index, _, err := prompt.Run()
	if err != nil {
		if IsCancel(err) {
			return nil, false, nil
		}

		return nil, false, err
	}

	selected := hosts[index]
	return &selected, true, nil
}

func IsCancel(err error) bool {
	return errors.Is(err, promptui.ErrInterrupt) || errors.Is(err, promptui.ErrEOF)
}

type item struct {
	Primary   string
	Secondary string
	Host      model.Host
}

func buildItems(hosts []model.Host) []item {
	items := make([]item, 0, len(hosts))
	for _, host := range hosts {
		items = append(items, item{
			Primary:   host.Alias,
			Secondary: subtitle(host),
			Host:      host,
		})
	}

	return items
}

func subtitle(host model.Host) string {
	parts := make([]string, 0, 2)
	if host.HostName != "" {
		identity := host.HostName
		if host.User != "" {
			identity = host.User + "@" + identity
		}
		parts = append(parts, identity)
	} else if host.User != "" {
		parts = append(parts, "user "+host.User)
	}
	if host.Port != "" {
		parts = append(parts, "port "+host.Port)
	}

	return strings.Join(parts, " | ")
}

func matches(item item, input string) bool {
	query := strings.TrimSpace(strings.ToLower(input))
	if query == "" {
		return true
	}

	return strings.Contains(filter.SearchText(item.Host), query)
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}
