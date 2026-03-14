package output

import (
	"encoding/json"
	"io"

	"github.com/holi87/sshpicker/internal/model"
)

type JSONPrinter struct{}

func NewJSONPrinter() JSONPrinter {
	return JSONPrinter{}
}

func (p JSONPrinter) PrintHosts(writer io.Writer, hosts []model.Host) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(hosts)
}
