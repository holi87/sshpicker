package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/grzegorzholak/sshpick/internal/model"
)

type Printer struct{}

func NewPrinter() Printer {
	return Printer{}
}

func (p Printer) PrintHosts(writer io.Writer, hosts []model.Host) error {
	tabWriter := tabwriter.NewWriter(writer, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tabWriter, "ALIAS\tHOSTNAME\tUSER\tPORT\tIDENTITY FILE\tPROXYJUMP\tSOURCE"); err != nil {
		return err
	}

	for _, host := range hosts {
		if _, err := fmt.Fprintf(
			tabWriter,
			"%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			host.Alias,
			valueOrDash(host.HostName),
			valueOrDash(host.User),
			valueOrDash(host.Port),
			valueOrDash(host.IdentityFile),
			valueOrDash(host.ProxyJump),
			valueOrDash(host.SourcePath),
		); err != nil {
			return err
		}
	}

	return tabWriter.Flush()
}

func valueOrDash(value string) string {
	if value == "" {
		return "-"
	}

	return value
}
