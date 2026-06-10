package stages

import (
	"taxidea/internal/httpclient"
	"taxidea/internal/reporter"
	"taxidea/internal/swagger"
)

type Context struct {
	Client   *httpclient.Client
	Reporter *reporter.Reporter
}

type Stage interface {
	Name()    string
	Enabled() bool
	Run(ep swagger.Endpoint, ctx *Context) reporter.Result
}