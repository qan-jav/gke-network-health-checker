# Go Notes

## Basic program
```go
package main      // runnable program
import "fmt"      // package for printing

func main() {     // program starts here
    fmt.Println("Hello")
}
```

## Comments
```go
// one line
/* many
   lines */
```

## Data types
| Type | Holds | Example |
|---|---|---|
| `int` | whole numbers (also negative) | `-5`, `42` |
| `uint` | only 0 and positive | `7` |
| `float64` | decimals | `3.14` |
| `string` | text | `"Hello"` |
| `bool` | true / false | `true` |

- Go is **statically typed**: a variable can't change type.
- **Zero values** (no value given): `0`, `""`, `false`
- Sizes like `int8` / `int64`: a bigger number holds bigger values. Too big a value → error.

## Variables
```go
var a int = 5     // long form, inside AND outside functions
var b = 5         // Go guesses the type
c := 5            // short form, ONLY inside functions
var d string      // no value → ""

var x, y int = 1, 2     // many on one line
```

## Naming rules
- Start with a letter or `_`, never a digit
- Only letters, digits, `_`. No spaces
- Case-sensitive: `age` ≠ `Age`
- Go style is **camelCase**: `myVariableName`
- ⚠️ **Capital first letter = public** (other packages can use it).
  That's why it's `checks.CheckDNS`, not `checks.checkDNS`.

## Constants
```go
const Pi = 3.14   // can't be changed later
```

## Printing
| Function | What it does |
|---|---|
| `fmt.Print(a, b)` | no new line |
| `fmt.Println(a, b)` | spaces between values + new line |
| `fmt.Printf("...", a)` | formatted, uses verbs below |

## Printf verbs
| Verb | For | Output |
|---|---|---|
| `%v` | any value | `15` |
| `%T` | type | `int` |
| `%d` | int | `15` |
| `%s` | string | `Hi` |
| `%q` | string in quotes | `"Hi"` |
| `%t` | bool | `true` |
| `%.2f` | float, 2 decimals | `3.14` |
| `%%` | a % sign | `%` |

- `\n` = new line
- 💡 Unsure? Use `%v`. Weird output? Check the type with `%T`.

## Arrays (fixed size)
```go
a := [3]int{1, 2, 3}
a[0]        // first item (index starts at 0)
a[2] = 50   // change an item
len(a)      // length → 3
```

## Slices (can grow, used much more than arrays)
```go
s := []int{1, 2, 3}         // no number = slice
s = append(s, 4, 5)         // add to the end → [1 2 3 4 5]
s[1:3]                      // items at index 1 and 2 → [2 3] (end not included)
m := make([]int, 5)         // empty slice with 5 zeros
len(s)                      // how many items now
cap(s)                      // how many fit before Go must grow it
```
- ⚠️ Always write `s = append(s, ...)`. `append` returns the new slice.
- My `sites` list and the IPs from `CheckDNS` are slices.

## Operators
| Kind | Operators | Example |
|---|---|---|
| Math | `+ - * / %` | `7 % 3` → `1` (remainder) |
| Add/remove 1 | `x++` `x--` | |
| Assign | `= += -= *= /=` | `x += 3` means `x = x + 3` |
| Compare | `== != > < >= <=` | gives `true`/`false` |
| Logic | `&&` (and), `\|\|` (or), `!` (not) | `age > 18 && hasID` |
| Bitwise | `& \| ^ << >>` | works on bits. Rarely needed |

- `/` with two ints drops the decimals: `7 / 2` → `3`

## If / else
```go
if took > time.Second {
    fmt.Println("slow")
} else if took > 500*time.Millisecond {
    fmt.Println("ok")
} else {
    fmt.Println("fast")
}
```
- No `()` around the condition, but `{}` are **required**.
- `else` must be on the same line as `}`.
- Short form, used all the time in Go:
```go
if err := doSomething(); err != nil {
    return err
}
```

## Switch
```go
switch status {
case 200:
    fmt.Println("OK")
case 301, 302:          // several values in one case
    fmt.Println("redirect")
default:                // when nothing matches
    fmt.Println("other")
}
```
- No `break` needed. Go stops after the matching case.

## Loops (Go only has `for`)
```go
for i := 0; i < 3; i++ { }          // classic counter
for x < 10 { }                      // like "while"
for { }                             // forever (my service will use this!)
for i, site := range sites { }      // loop over slice/map
for _, site := range sites { }      // _ = skip the index
```
- `continue` → skip to the next round
- `break` → stop the loop

## Functions
```go
func add(a int, b int) int {            // inputs → one output
    return a + b
}

func divide(a, b int) (int, error) {    // same types can share: a, b int
    if b == 0 {
        return 0, errors.New("divide by zero")
    }
    return a / b, nil                   // many outputs, error last
}

result, err := divide(10, 2)
```
- **Named returns**: `func f() (sum int)` then just `return`. Shorter, but less clear.
- **Recursion** = a function that calls itself. It needs a stop condition, or it never ends.

## Structs (group related data)
```go
type Target struct {
    Name string
    Host string
    Port int
}

t := Target{Name: "SEB", Host: "seb.se", Port: 443}
fmt.Println(t.Host)     // seb.se
t.Port = 8443           // change a field
```
- Like a row in a table. Field names with a capital letter are public.
- My project will use structs for config targets and check results.

## Maps (key → value)
```go
ports := map[string]int{"https": 443, "http": 80}
ports["ssh"] = 22            // add / change
p := ports["https"]          // read → 443
delete(ports, "http")        // remove
v, ok := ports["ftp"]        // ok = false if the key is missing
for key, value := range ports { }
```
- Order is **random** when looping.
- Missing key → zero value. Use `v, ok :=` to check that it really exists.
