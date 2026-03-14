package output

import (
	"fmt"
	"io"
)

type ListPrinter struct{}

func NewListPrinter() ListPrinter {
	return ListPrinter{}
}

func (p ListPrinter) PrintAliases(writer io.Writer, aliases []string) error {
	for _, alias := range aliases {
		if _, err := fmt.Fprintln(writer, alias); err != nil {
			return err
		}
	}

	return nil
}
