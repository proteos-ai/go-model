package metamodel

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// A module row says which Git commit the module was last deployed from, in
// four fields (Module.SourceRemote, SourceCommit, SourcePath, SourceIsDirty).
// The client that deploys reads them from the checkout and the service only
// stores them, so the rules for what they may hold are here, for both.

const (
	maxSourceRemoteLength = 2048
	maxSourcePathLength   = 1024
)

var (
	// sourceCommitPattern is a full Git object name: SHA-1 or SHA-256.
	sourceCommitPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	// scpLikeRemotePattern is git's `[user@]host:path` form of an SSH remote.
	// A one-letter host is left out: `C:\modules` is a path on Windows. So is
	// an `@` in the path: `user:password@host:path` would read as host `user`.
	// And so is a path that starts with a colon: `ext::/tmp/program` is not
	// host `ext` but git's `<helper>::<address>`, which runs a program on the
	// machine that clones.
	scpLikeRemotePattern = regexp.MustCompile(`^([A-Za-z0-9._][A-Za-z0-9._-]*@)?[A-Za-z0-9][A-Za-z0-9.-]+:[^\s\\@:][^\s\\@]*$`)
)

// NormalizeSourceRemote returns the form of a Git remote's URL a module row
// may hold, or "" when the remote is not one to record.
//
// The row is read by everyone who may read modules, and `pro module clone`
// hands the value to git. So it carries no credentials (no user, password or
// query on an http(s) URL, no password on an SSH one), and it is a remote
// another machine can reach over the network: http, https, ssh or git, or
// git's `[user@]host:path`. A path on the deployer's disk and every other
// transport (`ext::`, `file://`) normalize to "".
//
// It is idempotent: a value it returned normalizes to itself.
func NormalizeSourceRemote(raw string) string {
	remote := strings.TrimSpace(raw)
	if remote == "" || len(remote) > maxSourceRemoteLength || strings.HasPrefix(remote, "-") || hasSpaceOrControl(remote) {
		return ""
	}
	if !strings.Contains(remote, "://") {
		if scpLikeRemotePattern.MatchString(remote) {
			return remote
		}
		return ""
	}

	parsed, err := url.Parse(remote)
	if err != nil || parsed.Host == "" || strings.HasPrefix(parsed.Hostname(), "-") || parsed.Opaque != "" {
		return ""
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	switch parsed.Scheme {
	case "http", "https", "git":
		// A token is sometimes the user name alone (https://<token>@host/…).
		parsed.User = nil
	case "ssh":
		if parsed.User != nil {
			parsed.User = url.User(parsed.User.Username())
		}
	default:
		return ""
	}
	parsed.RawQuery, parsed.ForceQuery = "", false
	parsed.Fragment, parsed.RawFragment = "", ""
	return parsed.String()
}

// ValidateModuleSource checks the four source fields of a deploy.
//
// All empty is a deploy from a folder that is not in Git. Otherwise the commit
// is a full object name, and the other three describe that commit: they are
// empty without one. The remote is in NormalizeSourceRemote's form (empty for
// a checkout without a recordable remote), and the path is the module's
// folder inside the repository, slash-separated and relative, empty for the
// repository's top folder.
func ValidateModuleSource(remote string, commit string, sourcePath string, isDirty bool) error {
	if commit == "" {
		if remote != "" || sourcePath != "" || isDirty {
			return errors.New("source_remote, source_path and source_is_dirty describe source_commit and need it")
		}
		return nil
	}
	if !sourceCommitPattern.MatchString(commit) {
		return fmt.Errorf("source_commit %q is not a full Git commit id (40 or 64 lowercase hex digits)", commit)
	}
	if remote != "" && NormalizeSourceRemote(remote) != remote {
		return errors.New("source_remote must be an http, https, ssh or git remote without credentials")
	}
	if sourcePath != "" {
		isRelative := !strings.HasPrefix(sourcePath, "/") && sourcePath != ".." && !strings.HasPrefix(sourcePath, "../")
		if len(sourcePath) > maxSourcePathLength || !isRelative || sourcePath == "." || path.Clean(sourcePath) != sourcePath ||
			strings.Contains(sourcePath, `\`) || hasControl(sourcePath) {
			return fmt.Errorf("source_path %q must be a clean relative path inside the repository, with forward slashes", sourcePath)
		}
	}
	return nil
}

func hasControl(value string) bool {
	return strings.ContainsFunc(value, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

func hasSpaceOrControl(value string) bool {
	return hasControl(value) || strings.ContainsRune(value, ' ')
}
