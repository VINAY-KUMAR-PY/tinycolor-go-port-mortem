package differential

import (
	"encoding/json"
	"io"
	"time"
)

const floatTolerance = 1e-12

type Options struct {
	Seed          uint64
	Cases         int
	Corpus        string
	Results       string
	MaxMismatches int
	Timeout       time.Duration
	Reference     string
	Target        string
	Mode          string
	Verbose       bool
	Node          string
	Manifest      string
	SummaryName   string
}

type requestCase struct {
	ID      string
	Source  string
	Class   string
	Region  string
	Request map[string]any
}

type difference struct {
	Path      string `json:"path"`
	Category  string `json:"category"`
	Reference any    `json:"reference,omitempty"`
	Go        any    `json:"go,omitempty"`
}

type Mismatch struct {
	CaseID            string         `json:"caseId"`
	Source            string         `json:"source"`
	Class             string         `json:"class"`
	Signature         string         `json:"signature"`
	Difference        difference     `json:"difference"`
	Request           map[string]any `json:"request"`
	MinimizedRequest  map[string]any `json:"minimizedRequest"`
	Reproductions     int            `json:"reproductions"`
	Occurrences       int            `json:"occurrences"`
	RawEvidence       string         `json:"rawEvidence"`
	RawEvidenceSize   int64          `json:"rawEvidenceSize"`
	RawEvidenceSHA256 string         `json:"rawEvidenceSha256"`
}

type Manifest struct {
	Repository    string `json:"repository"`
	Commit        string `json:"commit"`
	Path          string `json:"path"`
	RawURL        string `json:"rawUrl"`
	SHA256        string `json:"sha256"`
	Size          int64  `json:"size"`
	License       string `json:"license"`
	LocalSnapshot string `json:"localSnapshot"`
}

type Summary struct {
	SchemaVersion       int            `json:"schemaVersion"`
	StartedUTC          string         `json:"startedUtc"`
	FinishedUTC         string         `json:"finishedUtc"`
	DurationSeconds     float64        `json:"durationSeconds"`
	Seed                uint64         `json:"seed"`
	Mode                string         `json:"mode"`
	CuratedPlanned      int            `json:"curatedPlanned"`
	GeneratedPlanned    int            `json:"generatedPlanned"`
	CuratedCompleted    int            `json:"curatedCompleted"`
	GeneratedCompleted  int            `json:"generatedCompleted"`
	ValidClassCompleted int            `json:"validClassCompleted"`
	InvalidClassDone    int            `json:"invalidClassCompleted"`
	ProbeRequests       int            `json:"probeRequests"`
	OperationCounts     map[string]int `json:"operationCounts"`
	FragileRegionCounts map[string]int `json:"fragileRegionCounts,omitempty"`
	Mismatches          []Mismatch     `json:"mismatches"`
	MismatchCategories  map[string]int `json:"mismatchCategories"`
	MismatchSignatures  map[string]int `json:"mismatchSignatures"`
	Timeouts            int            `json:"timeouts"`
	Crashes             int            `json:"crashes"`
	MalformedResponses  int            `json:"malformedResponses"`
	StoppedEarly        bool           `json:"stoppedEarly"`
	FloatTolerance      float64        `json:"floatTolerance"`
	Reference           Manifest       `json:"reference"`
	ReferencePath       string         `json:"referencePath"`
	TargetPath          string         `json:"targetPath"`
	GitCommit           string         `json:"gitCommit"`
	GoVersion           string         `json:"goVersion"`
	NodeVersion         string         `json:"nodeVersion"`
}

type runner struct {
	options   Options
	out       io.Writer
	diag      io.Writer
	reference *endpoint
	target    *endpoint
	summary   Summary
	started   time.Time
}

type corpusConfig struct {
	SchemaVersion int `json:"schemaVersion"`
	Expansion     struct {
		CSSNames       string   `json:"cssNames"`
		NameCaseForms  []string `json:"nameCaseForms"`
		IncludeAllHex3 bool     `json:"includeAllHex3"`
	} `json:"expansion"`
	Cases []struct {
		ID      string         `json:"id"`
		Class   string         `json:"class"`
		Note    string         `json:"note"`
		Request map[string]any `json:"request"`
	} `json:"cases"`
}

func cloneRequest(request map[string]any) map[string]any {
	data, _ := json.Marshal(request)
	var clone map[string]any
	_ = json.Unmarshal(data, &clone)
	return clone
}
