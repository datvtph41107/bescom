# AEL-02 — Go Programming Model

Input revision `1d999d7293a2a874be45697cdf854b5a57ea77cf`, 2026-12-14. Status EXPERIMENTED for AEL-02.01 only; candidate standard PROPOSED. Parent [Architectural Elaboration](architectural-elaboration.md). AEL-01 priority decisions remain DECISION_PENDING; proceeding with an independent reversible language lab does not approve them.

## AEL-02.01 — Value, mutation and error

Question: how does a simple business state change propagate through an ordinary Go function, and when is a pointer or method necessary?

Requirement basis: [Chapter 8 §8.1 and §8.3](../research/business-specification/08-user-identity.md), BR-03, ENG-08; AD-04 candidate. Identity is distinct from profile representation. Lab fixture: User(ID, Name); rename keeps ID and rejects blank/whitespace-only name. This is a synthetic validation assumption, not a new BR, canonical User structure or accepted name policy. No persistence, authentication, concurrency or HTTP claims.

### Primary reading

Accessed 2026-12-14. [Go Specification](https://go.dev/ref/spec) displayed language version go1.27, May 26, 2026. SECTION_READ: [Struct types](https://go.dev/ref/spec#Struct_types), [Calls](https://go.dev/ref/spec#Calls), [Method declarations](https://go.dev/ref/spec#Method_declarations), [Method expressions](https://go.dev/ref/spec#Method_expressions), [Errors](https://go.dev/ref/spec#Errors). [Effective Go, Pointers vs. Values](https://go.dev/doc/effective_go#pointers_vs_values) SECTION_READ; document's introduction notes its historical scope.

Supported findings: struct groups typed fields; arguments are assigned to function parameters; methods associate a function with a receiver type; a pointer receiver can mutate the addressed value; error is a predeclared interface. All arguments are passed by value, including pointers. Struct copy is not a recursive deep copy of referenced objects (e.g. slices/maps/pointers); this lab uses only int64 and string fields, with no mutable referenced state. No general speed or memory-allocation inference from value versus pointer. Method selection is a semantic/organization choice; not a requirement for a service layer.

### Reproduce

Isolated temporary directory in ChatGPT Linux amd64 container; Go 1.23.2 (not the user's WSL toolchain and older than the inspected spec; mechanisms used are supported by this compiler). No external dependencies. Save the following two files locally outside production source.

```go
// main.go
package main

import (
    "errors"
    "fmt"
    "strings"
)

type User struct {
    ID int64
    Name string
}

func renameCopy(u User, name string) {
    u.Name = name
}

func renamed(u User, name string) (User, error) {
    name = strings.TrimSpace(name)
    if name == "" {
        return u, errors.New("name is empty")
    }
    u.Name = name
    return u, nil
}

func (u *User) Rename(name string) error {
    if u == nil {
        return errors.New("user is nil")
    }
    updated, err := renamed(*u, name)
    if err != nil {
        return err
    }
    *u = updated
    return nil
}

func main() {
    u := User{ID: 1, Name: "An"}
    renameCopy(u, "Binh")
    fmt.Printf("copy: %d %s\n", u.ID, u.Name)
    updated, err := renamed(u, "Binh")
    fmt.Printf("return: original=%s result=%s id=%d err=%v\n", u.Name, updated.Name, updated.ID, err)
    err = u.Rename("Chi")
    fmt.Printf("pointer: %d %s err=%v\n", u.ID, u.Name, err)
    err = u.Rename("   ")
    fmt.Printf("invalid: %d %s err=%v\n", u.ID, u.Name, err)
}
```

```go
// main_test.go
package main

import "testing"

func TestCopy(t *testing.T) {
    u := User{1,"An"}
    renameCopy(u,"Binh")
    if u != (User{1,"An"}) { t.Fatal(u) }
}
func TestReturn(t *testing.T) {
    u := User{1,"An"}
    got,err:=renamed(u," Binh ")
    if err!=nil || got!=(User{1,"Binh"}) || u!=(User{1,"An"}) { t.Fatal(u,got,err) }
}
func TestPointer(t *testing.T) {
    u:=User{1,"An"}
    if err:=u.Rename("Chi"); err!=nil || u!=(User{1,"Chi"}) { t.Fatal(u,err) }
}
func TestInvalid(t *testing.T) {
    u:=User{1,"An"}
    got,err:=renamed(u,"  ")
    if err==nil || got!=u { t.Fatal(got,err) }
    if err:=u.Rename(" "); err==nil || u!=(User{1,"An"}) { t.Fatal(u,err) }
}
func TestNil(t *testing.T) {
    var u *User
    if err:=u.Rename("An"); err==nil { t.Fatal("expected error") }
}
```

Commands executed: `go version` (identify compiler); `go env GOOS GOARCH` (platform); `gofmt -w main.go main_test.go` (format lab files); `GOTOOLCHAIN=local go run main.go` (execute example); `GOTOOLCHAIN=local go test -v main.go main_test.go` (verify five cases without a module or external dependencies).

Observed output:
```text
copy: 1 An
return: original=An result=Binh id=1 err=<nil>
pointer: 1 Chi err=<nil>
invalid: 1 Chi err=name is empty
```

| Check | Expected | Actual |
|---|---|---|
| TestCopy | Original unchanged | PASS |
| TestReturn | New value, stable ID, original unchanged, trimmed name | PASS |
| TestPointer | Addressed User changed, stable ID | PASS |
| TestInvalid | Error and no mutation | PASS |
| TestNil | Explicit error rather than dereferencing nil | PASS |

First combined tool invocation timed out after successful program output before tests reported; a separate retry returned all 5 PASS, package result 0.007s. This is not a latency benchmark. Streaming invocation unavailable; direct retry succeeded. All other checks NOT_RUN / outside lab scope.

### Interpretation and proposed core standard

- A function with value input and explicit result is sufficient for this small transition. Caller chooses when to apply the result. A method is useful when behavior belongs naturally to a type; it is not an automatic architecture boundary.
- Pointer input/receiver expresses access to an existing addressed object; aliasing means other holders may observe mutation. It introduces nil/ownership questions. It does not make an operation persistent, atomic across requests or concurrency-safe.
- Return errors for anticipated invalid input, keep the prior state on failed validation in this operation. This is a local state guarantee, not a database transaction. Do not drop errors.
- Choose value or pointer from mutation/ownership semantics, not a blanket performance rule. Keep one rule implementation (the receiver delegates to renamed here solely for comparison). Do not retain both production paths without requirement.
- No repository, service, factory, DI framework or custom interface was necessary in this lab. No conclusion that they are unnecessary for all future scenarios. Standard library packages already provide reusable error/string/format behavior.

Decision status PROPOSED; no production code authorized. AEL-02.02 next: demonstrate two distinct identity types (UserID and WorkspaceID), assignment and compile-time errors, then function versus method and interface method sets when substitutability has a concrete need. Stop once semantic difference is understood; do not benchmark unrepresentative tiny operations. AEL-03 package/dependency follows only after language foundation is sufficient.
