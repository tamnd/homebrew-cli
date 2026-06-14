package homebrew

// Formula is the public output type for a Homebrew formula.
type Formula struct {
	Rank         int      `json:"rank"         csv:"rank"         tsv:"rank"`
	Name         string   `json:"name"         csv:"name"         tsv:"name"`
	FullName     string   `json:"full_name"    csv:"full_name"    tsv:"full_name"`
	Desc         string   `json:"desc"         csv:"desc"         tsv:"desc"`
	License      string   `json:"license"      csv:"license"      tsv:"license"`
	Homepage     string   `json:"homepage"     csv:"homepage"     tsv:"homepage"`
	Version      string   `json:"version"      csv:"version"      tsv:"version"`
	Tap          string   `json:"tap"          csv:"tap"          tsv:"tap"`
	Dependencies []string `json:"dependencies" csv:"dependencies" tsv:"dependencies"`
	URL          string   `json:"url"          csv:"url"          tsv:"url"`
}

// Cask is the public output type for a Homebrew cask.
type Cask struct {
	Rank     int    `json:"rank"     csv:"rank"     tsv:"rank"`
	Token    string `json:"token"    csv:"token"    tsv:"token"`
	Name     string `json:"name"     csv:"name"     tsv:"name"`
	Desc     string `json:"desc"     csv:"desc"     tsv:"desc"`
	Homepage string `json:"homepage" csv:"homepage" tsv:"homepage"`
	Version  string `json:"version"  csv:"version"  tsv:"version"`
	URL      string `json:"url"      csv:"url"      tsv:"url"`
}
