package router

import (
	"fmt"
	"net/url"
	"strings"
)

type segment struct {
	literal  string
	argName  string
	optional bool
}

type Pattern struct {
	raw      string
	segments []segment
}

func CompilePattern(raw string) (*Pattern, error) {
	if raw == "" || raw[0] != '/' {
		return nil, fmt.Errorf("path pattern must start with /")
	}

	parts := splitPath(raw)
	segments := make([]segment, 0, len(parts))
	seenOptional := false
	for _, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			name := strings.TrimSuffix(strings.TrimPrefix(part, "{"), "}")
			optional := strings.HasSuffix(name, "?")
			name = strings.TrimSuffix(name, "?")
			if name == "" {
				return nil, fmt.Errorf("empty arg name in pattern %q", raw)
			}
			if seenOptional && !optional {
				return nil, fmt.Errorf("required arg cannot follow optional arg in pattern %q", raw)
			}
			if optional {
				seenOptional = true
			}
			segments = append(segments, segment{argName: name, optional: optional})
			continue
		}
		if seenOptional {
			return nil, fmt.Errorf("literal segment cannot follow optional arg in pattern %q", raw)
		}
		segments = append(segments, segment{literal: part})
	}

	return &Pattern{raw: raw, segments: segments}, nil
}

func (p *Pattern) Match(path string, defaults map[string]string) (map[string]string, bool) {
	parts := splitPath(path)
	required := 0
	for _, seg := range p.segments {
		if !seg.optional {
			required++
		}
	}
	if len(parts) < required || len(parts) > len(p.segments) {
		return nil, false
	}

	args := map[string]string{}
	for i, seg := range p.segments {
		if i >= len(parts) {
			if seg.argName != "" && seg.optional {
				args[seg.argName] = defaults[seg.argName]
			}
			continue
		}
		part, err := url.PathUnescape(parts[i])
		if err != nil {
			return nil, false
		}
		if seg.argName == "" {
			if seg.literal != parts[i] {
				return nil, false
			}
			continue
		}
		args[seg.argName] = part
	}

	for _, seg := range p.segments {
		if seg.argName != "" && seg.optional {
			if _, ok := args[seg.argName]; !ok {
				args[seg.argName] = defaults[seg.argName]
			}
		}
	}

	return args, true
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}
