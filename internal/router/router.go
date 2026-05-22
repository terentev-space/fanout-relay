package router

import (
	"fmt"
	"strings"

	"fanout-relay/internal/config"
)

type Route struct {
	Config  *config.RouteConfig
	Pattern *Pattern
	Methods map[string]struct{}
}

type Router struct {
	routes []Route
}

type Match struct {
	Route *config.RouteConfig
	Args  map[string]string
}

func New(routes []config.RouteConfig) (*Router, error) {
	compiled := make([]Route, 0, len(routes))
	for i := range routes {
		route := &routes[i]
		if !route.Enabled {
			continue
		}
		pattern, err := CompilePattern(route.Path)
		if err != nil {
			return nil, fmt.Errorf("route %q path: %w", route.Name, err)
		}
		methods := map[string]struct{}{}
		for _, method := range route.Methods {
			methods[strings.ToUpper(method)] = struct{}{}
		}
		compiled = append(compiled, Route{Config: route, Pattern: pattern, Methods: methods})
	}
	return &Router{routes: compiled}, nil
}

func (r *Router) Match(method, path string) (*Match, bool) {
	method = strings.ToUpper(method)
	for i := range r.routes {
		route := &r.routes[i]
		if len(route.Methods) > 0 {
			if _, ok := route.Methods[method]; !ok {
				continue
			}
		}
		args, ok := route.Pattern.Match(path, route.Config.Defaults.Args)
		if !ok {
			continue
		}
		return &Match{Route: route.Config, Args: args}, true
	}
	return nil, false
}

func (r *Router) MatchPath(path string) (*Match, bool) {
	for i := range r.routes {
		route := &r.routes[i]
		args, ok := route.Pattern.Match(path, route.Config.Defaults.Args)
		if !ok {
			continue
		}
		return &Match{Route: route.Config, Args: args}, true
	}
	return nil, false
}

func MethodAllowed(route *config.RouteConfig, method string) bool {
	if len(route.Methods) == 0 {
		return true
	}
	method = strings.ToUpper(method)
	for _, allowed := range route.Methods {
		if strings.ToUpper(allowed) == method {
			return true
		}
	}
	return false
}
