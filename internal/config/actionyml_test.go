package config_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/mpyw/moneyforward-paypaysec-bridge-action/v3/internal/config"
)

// action.yml and this package are two statements of the same contract: the set
// of values a run is given, and what each is called.
//
// The naming rule is one line — the variable is the input, upper-cased, with
// hyphens as underscores — and a rule that lives only in a doc comment is one
// each new value gets to reinterpret. Left to care, a set of names drifts into
// a set of conventions, and then a reader needs a translation table to follow
// a value from the workflow to the code.
//
// These tests are the rule, so it cannot drift.

var (
	actionYMLInputHeadPattern = regexp.MustCompile(`(?m)^  ([a-z0-9-]+):$`)
	actionYMLEnvPattern       = regexp.MustCompile(`(?m)^\s+([A-Z0-9_]+): \$\{\{ inputs\.([a-z0-9-]+) \}\}$`)
)

// optionalActionYMLInputs are inputs a caller may leave out. Listed rather
// than inferred: an input silently exempting itself from `required: true` is
// how a credential would come through empty.
var optionalActionYMLInputs = map[string]bool{
	"go-version-file":           true,
	"allow-emptying-categories": true,

	// One of these two has to be supplied and neither can be marked required:
	// the second is the first's former name, kept so existing callers keep
	// working. Which one is present is checked at load, by name.
	"moneyforward-paypaysec-asset-id": true,
	"moneyforward-asset-id":           true,

	// Every source is optional, and a source is all of its inputs or none of
	// them — checked at load rather than by the action, because "some of them"
	// is a misconfiguration and not a smaller job. A run with no source at all
	// is refused there too.
	"paypaysec-username":             true,
	"paypaysec-password":             true,
	"moneyforward-manulife-asset-id": true,
	"manulife-username":              true,
	"manulife-password":              true,
	"manulife-acquisition-yen":       true,
}

// actionYMLNonEnvInputs are inputs that never reach the environment.
var actionYMLNonEnvInputs = map[string]bool{"go-version-file": true}

// envNameForActionYMLInput is the rule, as a function.
func envNameForActionYMLInput(input string) string {
	return strings.ToUpper(strings.ReplaceAll(input, "-", "_"))
}

func TestActionEnvNamesFollowTheInputNames(t *testing.T) {
	body := readActionYML(t)

	pairs := actionYMLEnvPattern.FindAllStringSubmatch(body, -1)
	if len(pairs) == 0 {
		t.Fatal("no `NAME: ${{ inputs.x }}` mappings found in action.yml; the parser or the file changed")
	}
	for _, m := range pairs {
		env, input := m[1], m[2]
		if want := envNameForActionYMLInput(input); env != want {
			t.Errorf("action.yml maps %s to %s; the rule says %s", input, env, want)
		}
	}
}

// TestEveryCredentialInputIsRead ties the action's declared inputs to what the
// program actually reads.
//
// An input nothing reads is a value a caller is asked for and never given a use
// for. A variable read but not declared is worse: it works for whoever set it
// by hand and fails for everyone using the action as documented.
func TestEveryCredentialInputIsRead(t *testing.T) {
	declared := map[string]bool{}
	for name := range actionYMLInputs(t) {
		if actionYMLNonEnvInputs[name] {
			continue
		}
		declared[envNameForActionYMLInput(name)] = true
	}

	read := map[string]bool{}
	for _, name := range config.Inputs() {
		read[name] = true
	}

	for name := range declared {
		if !read[name] {
			t.Errorf("action.yml declares %s but nothing reads it", name)
		}
	}
	for name := range read {
		if !declared[name] {
			t.Errorf("%s is read but action.yml does not declare it; a caller using "+
				"the action has no way to supply it", name)
		}
	}
}

// TestEveryCredentialInputIsRequired guards the failure mode a missing
// `required: true` produces: the action runs, the variable is empty, and the
// run fails at whichever step first needs it rather than at its declaration.
func TestEveryCredentialInputIsRequired(t *testing.T) {
	for name, body := range actionYMLInputs(t) {
		if optionalActionYMLInputs[name] {
			continue
		}
		if !strings.Contains(body, "required: true") {
			t.Errorf("input %s is not required, so a caller omitting it gets an empty "+
				"value instead of an error", name)
		}
	}
}

// actionYMLInputs returns each input in action.yml and the body of its
// declaration.
//
// Scoped to the inputs block on purpose. A pattern loose enough to run over the
// whole file also matches `steps:` under `runs:`, which is how the first
// version of this test reported that the action declares an input called STEPS.
func actionYMLInputs(t *testing.T) map[string]string {
	t.Helper()
	body := readActionYML(t)

	start := strings.Index(body, "\ninputs:\n")
	end := strings.Index(body, "\nruns:\n")
	if start < 0 || end < 0 || end < start {
		t.Fatal("could not find the inputs block in action.yml")
	}
	block := body[start:end]

	heads := actionYMLInputHeadPattern.FindAllStringSubmatchIndex(block, -1)
	if len(heads) == 0 {
		t.Fatal("no inputs found in action.yml; the parser or the file changed")
	}

	out := map[string]string{}
	for i, h := range heads {
		name := block[h[2]:h[3]]

		stop := len(block)
		if i+1 < len(heads) {
			stop = heads[i+1][0]
		}
		out[name] = block[h[1]:stop]
	}
	return out
}

func readActionYML(t *testing.T) string {
	t.Helper()
	// From internal/config to the repository root.
	b, err := os.ReadFile("../../action.yml")
	if err != nil {
		t.Fatalf("read action.yml: %v", err)
	}
	return string(b)
}
