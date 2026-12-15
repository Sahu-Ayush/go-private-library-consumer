# Private Go Modules POC

A practical proof of concept demonstrating how to publish a private Go module in GitHub and consume it from a separate Go application using Git over SSH.

## 1. POC objectives

This POC demonstrates how to:

- Create and version a reusable Go library.
- Publish the library in a private GitHub repository.
- Configure a dedicated SSH key for repository access.
- Configure Go to recognize private module paths.
- Configure Git URL rewriting so Go's HTTPS-shaped Git URL is transported over SSH.
- Consume a tagged private module from another Go project.
- Verify the dependency can be downloaded into a fresh module cache.

## 2. Architecture and repositories

| Item | Value |
|---|---|
| GitHub owner | `Sahu-Ayush` |
| Private library repository | `go-private-library-poc` |
| Consumer repository | `go-private-library-consumer` |
| Library module path | `github.com/sahu-ayush/go-private-library-poc` |
| Consumer module path | `github.com/sahu-ayush/go-private-library-consumer` |
| Package path | `github.com/sahu-ayush/go-private-library-poc/greetings` |
| Released version | `v1.0.0` |
| Go version used | `1.25.5` |
| Development platform | macOS Apple Silicon (`darwin/arm64`), zsh |
| Workspace directory | `~/mac-wd/golang-dir` |

The library and consumer are separate repositories and separate Go modules.

## 3. Repository structure

### Private library

```text
go-private-library-poc/
├── go.mod
└── greetings/
    ├── greetings.go
    └── greetings_test.go
```

### Consumer application

```text
go-private-library-consumer/
├── go.mod
├── go.sum
└── main.go
```

## 4. Library implementation

### `go.mod`

```go
module github.com/sahu-ayush/go-private-library-poc

go 1.25.5
```

The module directive establishes the canonical module path. Keep its spelling and casing consistent across imports, `go get`, and `go.mod`.

### `greetings/greetings.go`

```go
package greetings

import "fmt"

// Hello returns a personalized greeting.
func Hello(name string) string {
    return fmt.Sprintf("Hello, %s! Welcome to private Go modules.", name)
}
```

### `greetings/greetings_test.go`

```go
package greetings

import "testing"

func TestHello(t *testing.T) {
    got := Hello("Ayush")
    want := "Hello, Ayush! Welcome to private Go modules."

    if got != want {
        t.Errorf("Hello() = %q, want %q", got, want)
    }
}
```

Run tests from the library repository:

```bash
go test -v ./...
```

Expected result: `TestHello` passes.

## 5. Dedicated SSH identity

A separate SSH key was created for this POC rather than reusing the existing personal SSH identity.

- Private key: `~/.ssh/github-go-private-poc`
- Public key: `~/.ssh/github-go-private-poc.pub`
- SSH alias: `github-go-private-poc`

The public key was added to the GitHub account's SSH keys. The private key remains on the local machine and must never be committed or shared.

### SSH configuration

The following host entry was added to `~/.ssh/config`:

```sshconfig
Host github-go-private-poc
  HostName github.com
  User git
  AddKeysToAgent yes
  UseKeychain yes
  IdentityFile ~/.ssh/github-go-private-poc
  IdentitiesOnly yes
```

`IdentitiesOnly yes` tells SSH to use the configured identity for this host rather than trying every available identity.

Load the key into the macOS SSH agent/keychain:

```bash
ssh-add --apple-use-keychain ~/.ssh/github-go-private-poc
```

Verify the loaded identities:

```bash
ssh-add -l
```

Test authentication:

```bash
ssh -T git@github-go-private-poc
```

A successful GitHub authentication message confirms that GitHub recognizes the key. GitHub does not provide interactive shell access; that message is expected.

### Library repository remote

The library repository's remote uses the SSH alias:

```bash
git remote -v
```

Expected URL shape:

```text
git@github-go-private-poc:Sahu-Ayush/go-private-library-poc.git
```

Check repository access:

```bash
git ls-remote origin
```

## 6. Configure Go for private modules

Configure `GOPRIVATE`:

```bash
go env -w 'GOPRIVATE=github.com/sahu-ayush/*'
```

Inspect the relevant settings:

```bash
go env GOPRIVATE GONOPROXY GONOSUMDB GOPROXY
```

When `GONOPROXY` and `GONOSUMDB` are not explicitly overridden, Go derives their default private-module patterns from `GOPRIVATE`.

| Variable | Purpose |
|---|---|
| `GOPRIVATE` | Identifies module paths considered private. |
| `GONOPROXY` | Tells Go not to use the module proxy for matching paths. |
| `GONOSUMDB` | Tells Go not to query the public checksum database for matching paths. |
| `GOPROXY` | Configures the module proxy source/order generally used for module downloads. |

Important: `GOPRIVATE` is not an authentication mechanism. It does not create credentials or grant repository access. Git/SSH authentication does that.

The shell is zsh. Quote wildcard-containing values when setting them to prevent shell glob expansion:

```bash
go env -w 'GOPRIVATE=github.com/sahu-ayush/*'
```

## 7. Configure Git URL rewriting

Go recognizes GitHub as a VCS host and may ask Git to access a repository using an HTTPS-shaped URL. Git can rewrite that URL to the dedicated SSH alias.

Configure the rewrite:

```bash
git config --global \
  url."git@github-go-private-poc:Sahu-Ayush/go-private-library-poc".insteadOf \
  "https://github.com/sahu-ayush/go-private-library-poc"
```

Inspect the rule:

```bash
git config --global --get-regexp '^url\.'
```

Test the rewrite independently:

```bash
GIT_TRACE=1 git ls-remote https://github.com/sahu-ayush/go-private-library-poc
```

The important trace line should contain an SSH invocation similar to:

```text
ssh ... git@github-go-private-poc 'git-upload-pack ...'
```

This is the proof that Git rewrote the HTTPS URL and used the SSH alias. The command may still display the original HTTPS URL as its input; the trace reveals the transport actually invoked.

The rule is stored in the user's global Git configuration, but its `insteadOf` prefix is specific to this repository URL. It does not automatically rewrite every GitHub repository.

## 8. Version and publish the private library

From the library repository:

```bash
git status
git add go.mod greetings/
git commit -m "feat: add greetings package"
git push origin main
```

Create and push the semantic version tag:

```bash
git tag -a v1.0.0 -m "Release go-private-library-poc v1.0.0"
git push origin v1.0.0
```

Verify remote refs:

```bash
git ls-remote --tags origin
```

An annotated tag can show two entries:

- `refs/tags/v1.0.0`: the annotated tag object.
- `refs/tags/v1.0.0^{}`: the commit to which the annotated tag resolves (the peeled commit).

For this POC, the tag resolves to commit:

```text
e409062f21fc2585e40a1817d7c812ece8df14ce
```

A tag is a version reference; it is not a copy of the source code.

## 9. Consume the private module

From the consumer repository:

```bash
cd ~/mac-wd/golang-dir/go-private-library-consumer

go mod init github.com/sahu-ayush/go-private-library-consumer
```

Download the package at the exact release:

```bash
go get github.com/sahu-ayush/go-private-library-poc/greetings@v1.0.0
```

### Consumer `main.go`

```go
package main

import (
    "fmt"

    "github.com/sahu-ayush/go-private-library-poc/greetings"
)

func main() {
    message := greetings.Hello("Ayush")
    fmt.Println(message)
}
```

Reconcile module requirements:

```bash
go mod tidy
```

Expected `go.mod`:

```go
module github.com/sahu-ayush/go-private-library-consumer

go 1.25.5

require github.com/sahu-ayush/go-private-library-poc v1.0.0
```

Run the application:

```bash
go run .
```

Expected output:

```text
Hello, Ayush! Welcome to private Go modules.
```

Other useful checks:

```bash
go list -m all
go test ./...
go build .
```

`go test ./...` in the consumer may report `[no test files]`. That means the packages compiled successfully but the consumer contains no test functions; it is not a test failure.

## 10. Verify a fresh download

A fresh module cache proves the module can be retrieved independently of an already populated default module cache. It avoids deleting all of the user's existing Go module cache.

```bash
mkdir -p /tmp/go-private-poc-modcache

GOMODCACHE=/tmp/go-private-poc-modcache \
go mod download -x github.com/sahu-ayush/go-private-library-poc@v1.0.0
```

Verify the downloaded module directory:

```bash
ls /tmp/go-private-poc-modcache/github.com/sahu-ayush/
```

Expected:

```text
go-private-library-poc@v1.0.0
```

For an isolated Git transport check:

```bash
GIT_TRACE=1 git ls-remote https://github.com/sahu-ayush/go-private-library-poc
```

Expected evidence in the trace:

```text
ssh ... git@github-go-private-poc ...
```

This independently proves that Git URL rewriting uses the SSH alias. The fresh Go module-cache download proves Go can retrieve the module. Together, these tests validate the private-module workflow.

## 11. What `go.sum` does

The consumer's `go.sum` records cryptographic checksums for downloaded module content and its `go.mod` file. It helps Go verify that downloaded content matches the expected content.

It does **not** contain the SSH private key, GitHub password, or authentication token. It is normal to commit `go.sum` to source control.

## 12. Troubleshooting guide

| Symptom | What to inspect |
|---|---|
| `repository not found` or access denied | Confirm repository visibility, GitHub account access, public key registration, and SSH alias. |
| `Permission denied (publickey)` | Run `ssh -T git@github-go-private-poc`, inspect `ssh-add -l`, and check `~/.ssh/config`. |
| Go tries the public module proxy | Check `go env GOPRIVATE GONOPROXY GONOSUMDB GOPROXY`. |
| Go cannot find the module/version | Check the module path, case, pushed tag, and `git ls-remote --tags origin`. |
| Git uses an unexpected identity | Inspect SSH host matching and `IdentitiesOnly yes`; run SSH with verbose mode if necessary. |
| A local change does not appear in the consumer | The consumer uses the tagged module version, not the library's uncommitted working tree. Publish a new version or use a deliberate local development workflow such as `go.work` or `replace`. |
| `go test` says `[no test files]` | The package compiled, but no test functions were found in that package. |

Useful diagnostic commands:

```bash
go env GOPRIVATE GONOPROXY GONOSUMDB GOPROXY GOMODCACHE
git config --global --get-regexp '^url\.'
ssh -T git@github-go-private-poc
GIT_TRACE=1 git ls-remote https://github.com/sahu-ayush/go-private-library-poc
go list -m all
go mod graph
```

Avoid running `go clean -modcache` just to refresh one dependency: it deletes the entire module download cache. Prefer a temporary `GOMODCACHE` as shown above.

## 13. Security and operational considerations

- Never commit or share `~/.ssh/github-go-private-poc`.
- Register only the public key (`.pub`) with GitHub.
- Keep the SSH key permissions restrictive.
- Use a dedicated key when you want to isolate access for a specific workflow or repository.
- Review global Git URL rewrite rules because they affect Git commands run by your user account.
- Keep private module paths consistent and lowercase.
- Pin released versions in applications rather than depending on an unreviewed moving branch.
- Protect release tags and use a deliberate release process for production libraries.
- Do not put credentials in `go.mod`, `go.sum`, shell scripts, or repository files.

## 14. POC completion checklist

- [x] Private library repository created.
- [x] Library package and unit test implemented.
- [x] Unit test passed.
- [x] Dedicated SSH key created and registered with GitHub.
- [x] SSH alias configured and authentication verified.
- [x] Private Go module environment configured.
- [x] Git HTTPS-to-SSH rewrite configured.
- [x] Version `v1.0.0` tagged and pushed.
- [x] Consumer module created.
- [x] Private dependency downloaded and imported.
- [x] Consumer application executed successfully.
- [x] Fresh module-cache download succeeded.
- [x] Git trace confirmed SSH transport through the dedicated alias.

## 15. Next learning topic

The natural next topic is **`go.work` vs `replace`**:

- `replace` redirects a specific module dependency to another module version or local directory.
- `go.work` defines a workspace containing multiple local modules, making coordinated local development easier.

These are useful when changing a library and its consumer together before publishing the next library release.
