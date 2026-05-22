package buildinfo

const (
	Author = "Ivan Terentev"
	URL    = "https://github.com/terentev-space/fanout-relay"
)

var (
	Version   = "dev"
	BuildYear = "2026"
)

type Info struct {
	Version   string `json:"version"`
	BuildYear string `json:"build_year"`
	Author    string `json:"author"`
	URL       string `json:"url"`
}

func Current() Info {
	return Info{
		Version:   Version,
		BuildYear: BuildYear,
		Author:    Author,
		URL:       URL,
	}
}
