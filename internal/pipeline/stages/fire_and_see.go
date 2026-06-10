package stages

import (
	"taxidea/internal/param"
	"taxidea/internal/reporter"
	"taxidea/internal/swagger"
)

type FireAndSee struct {
	enabled  bool
	resolver *param.Resolver
	factory  *param.PayloadFactory
}

func NewFireAndSee(resolver *param.Resolver, factory *param.PayloadFactory) *FireAndSee {
	return &FireAndSee{
		enabled:  true, // hardcode por ora
		resolver: resolver,
		factory:  factory,
	}
}

func (s *FireAndSee) Name()    string { return "fire_and_see" }
func (s *FireAndSee) Enabled() bool   { return s.enabled }

func (s *FireAndSee) Run(ep swagger.Endpoint, ctx *Context) reporter.Result {
	path := s.resolver.Resolve(ep.Path)
	body := s.factory.Build(ep.BodySchema)

	resp, err := ctx.Client.Do(ep.Method, path, body)
	if err != nil {
		return reporter.Result{
			Stage:  s.Name(),
			Method: ep.Method,
			Path:   path,
			Err:    err,
		}
	}

	return reporter.Result{
		Stage:       s.Name(),
		Method:      ep.Method,
		Path:        path,
		StatusCode:  resp.StatusCode,
		ElapsedMS:   resp.ElapsedMS,
		BodyBytes:   resp.Body,
		ContentType: resp.ContentType,
	}
}