// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type E struct {
}

// The Java class E has subclasses so its variables are this interface
type IE interface {
    E_() *E
    NewInstance() IE
}

func (this *E) E_() *E {
    return this
}

var E_E IE 

func NewE() *E {
javaObject := new(E)
 return JavaInit_NewE(javaObject, javaObject) }
func JavaInit_NewE(this *E, javaSelf any) *E {
E_EnsureInitialized()

    
    return this
}


func (this *E) NewInstance() IE {
        return (*E_E_Access())
}


var E_classInit JavaClassInit
func E_EnsureInitialized() {
E_classInit.Ensure(func() {
E_E = NewE()
})
}
func E_E_Access() *IE { E_EnsureInitialized(); return &E_E }
