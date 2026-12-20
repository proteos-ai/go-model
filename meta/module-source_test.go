package metamodel

import (
	"strings"
	"testing"
)

func TestNormalizeSourceRemoteKeepsNoCredentials(t *testing.T) {
	for raw, want := range map[string]string{
		// Left as they are.
		"https://api.proteos.ai/source/git/7a15b4b5-af8c-4c48-8dbe-4a10b1e598cd/modules.git": "https://api.proteos.ai/source/git/7a15b4b5-af8c-4c48-8dbe-4a10b1e598cd/modules.git",
		"https://github.com/acme/modules.git":                                                "https://github.com/acme/modules.git",
		"http://localhost:3020/source/git/org/modules.git":                                   "http://localhost:3020/source/git/org/modules.git",
		"git@github.com:acme/modules.git":                                                    "git@github.com:acme/modules.git",
		"github.com:acme/modules.git":                                                        "github.com:acme/modules.git",
		"ssh://git@github.com:22/acme/modules.git":                                           "ssh://git@github.com:22/acme/modules.git",
		"git://example.com/acme/modules.git":                                                 "git://example.com/acme/modules.git",
		"  https://github.com/acme/modules.git\n":                                            "https://github.com/acme/modules.git",
		"HTTPS://github.com/acme/modules.git":                                                "https://github.com/acme/modules.git",

		// Credentials go, wherever a URL can carry them.
		"https://ada:ghp_secret@github.com/acme/modules.git":          "https://github.com/acme/modules.git",
		"https://ghp_secret@github.com/acme/modules.git":              "https://github.com/acme/modules.git",
		"https://x-access-token:pak_secret@api.proteos.ai/source/x":   "https://api.proteos.ai/source/x",
		"https://github.com/acme/modules.git?access_token=secret":     "https://github.com/acme/modules.git",
		"https://github.com/acme/modules.git#secret":                  "https://github.com/acme/modules.git",
		"ssh://git:secret@github.com/acme/modules.git":                "ssh://git@github.com/acme/modules.git",
		"git://secret@example.com/acme/modules.git":                   "git://example.com/acme/modules.git",
		"https://ada:p%40ss%2Fword@github.com/acme/modules.git?a=b#c": "https://github.com/acme/modules.git",

		// Not a remote another machine can clone, or not one to hand to git.
		"":                               "",
		"/srv/git/modules.git":           "",
		"../modules":                     "",
		"modules.git":                    "",
		`C:\src\modules`:                 "",
		"C:/src/modules":                 "",
		"file:///srv/git/modules.git":    "",
		"ext::sh -c touch% /tmp/pwned":   "",
		"ext::ssh://example.com/x":       "",
		"ext::/tmp/program":              "",
		"fd::17/modules":                 "",
		"git@ext::/tmp/program":          "",
		"--upload-pack=touch /tmp/pwned": "",
		"-oProxyCommand=x:y":             "",
		"ssh://-oProxyCommand=x/y":       "",
		"https:///no-host":               "",
		"https://github.com/a b":         "",
		"ada:secret@github.com:acme/x":   "",
		"https://ada:pa ss@github.com/x": "",
		"https://github.com/" + strings.Repeat("a", 2048): "",
	} {
		got := NormalizeSourceRemote(raw)
		if got != want {
			t.Errorf("NormalizeSourceRemote(%q) = %q, want %q", raw, got, want)
		}
		if again := NormalizeSourceRemote(got); again != got {
			t.Errorf("not idempotent: %q normalizes to %q, and that to %q", raw, got, again)
		}
		if strings.Contains(got, "secret") {
			t.Errorf("NormalizeSourceRemote(%q) = %q still holds the credential", raw, got)
		}
	}
}

func TestValidateModuleSource(t *testing.T) {
	const sha1 = "0123456789abcdef0123456789abcdef01234567"
	const sha256 = sha1 + "0123456789abcdef01234567"
	const remote = "https://github.com/acme/modules.git"

	type source struct {
		remote, commit, path string
		isDirty              bool
	}
	for name, valid := range map[string]source{
		"not in git":              {},
		"commit only":             {commit: sha1},
		"sha-256 repository":      {commit: sha256},
		"at the top of the repo":  {remote: remote, commit: sha1},
		"in a folder":             {remote: remote, commit: sha1, path: "modules/tasks"},
		"dirty":                   {remote: remote, commit: sha1, path: "tasks", isDirty: true},
		"no recordable remote":    {commit: sha1, path: "tasks", isDirty: true},
		"ssh remote":              {remote: "git@github.com:acme/modules.git", commit: sha1},
		"a folder with odd names": {remote: remote, commit: sha1, path: "my modules/täsks..v2"},
	} {
		if err := ValidateModuleSource(valid.remote, valid.commit, valid.path, valid.isDirty); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, invalid := range map[string]source{
		"remote without a commit":  {remote: remote},
		"path without a commit":    {path: "tasks"},
		"dirty without a commit":   {isDirty: true},
		"short commit":             {remote: remote, commit: "0123456"},
		"a branch name":            {remote: remote, commit: "main"},
		"uppercase commit":         {remote: remote, commit: strings.ToUpper(sha1)},
		"commit with a newline":    {remote: remote, commit: sha1 + "\n"},
		"remote with a password":   {remote: "https://ada:secret@github.com/acme/modules.git", commit: sha1},
		"remote with a user":       {remote: "https://secret@github.com/acme/modules.git", commit: sha1},
		"remote with a query":      {remote: remote + "?token=secret", commit: sha1},
		"local remote":             {remote: "/srv/git/modules.git", commit: sha1},
		"ext transport":            {remote: "ext::sh -c id", commit: sha1},
		"ext transport, no space":  {remote: "ext::/tmp/program", commit: sha1},
		"remote that is an option": {remote: "--upload-pack=id", commit: sha1},
		"absolute path":            {remote: remote, commit: sha1, path: "/etc"},
		"path out of the repo":     {remote: remote, commit: sha1, path: "../other"},
		"path through the parent":  {remote: remote, commit: sha1, path: "tasks/../../other"},
		"just the parent":          {remote: remote, commit: sha1, path: ".."},
		"a dot for the top":        {remote: remote, commit: sha1, path: "."},
		"trailing slash":           {remote: remote, commit: sha1, path: "tasks/"},
		"backslashes":              {remote: remote, commit: sha1, path: `modules\tasks`},
		"path with a control char": {remote: remote, commit: sha1, path: "tasks\x00"},
		"path too long":            {remote: remote, commit: sha1, path: strings.Repeat("a", 1025)},
	} {
		if err := ValidateModuleSource(invalid.remote, invalid.commit, invalid.path, invalid.isDirty); err == nil {
			t.Errorf("%s: accepted %+v", name, invalid)
		}
	}
}
