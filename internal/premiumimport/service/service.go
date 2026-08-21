package service

import (
	"insurance/internal/premiumimport/cache"
	"insurance/internal/premiumimport/exporter"
	"insurance/internal/premiumimport/parser"
)

type Importer struct {
	Parser   *parser.Parser
	Cache    *cache.Cache
	Exporter *exporter.Exporter
}

func (i *Importer) Submit(id, body string) {
	parsed := i.Parser.Parse(body)
	i.Cache.Save(id, parsed)
	i.Exporter.Queue(id, parsed)
}
