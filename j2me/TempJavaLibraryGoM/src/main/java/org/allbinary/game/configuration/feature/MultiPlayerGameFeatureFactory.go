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

type MultiPlayerGameFeatureFactory struct {
}

var MultiPlayerGameFeatureFactory_Instance *MultiPlayerGameFeatureFactory 


func MultiPlayerGameFeatureFactory_GetInstance() *MultiPlayerGameFeatureFactory {
MultiPlayerGameFeatureFactory_EnsureInitialized()

        return (*MultiPlayerGameFeatureFactory_Instance_Access())
}


func NewMultiPlayerGameFeatureFactory() *MultiPlayerGameFeatureFactory {
javaObject := new(MultiPlayerGameFeatureFactory)
 return JavaInit_NewMultiPlayerGameFeatureFactory(javaObject, javaObject) }
func JavaInit_NewMultiPlayerGameFeatureFactory(this *MultiPlayerGameFeatureFactory, javaSelf any) *MultiPlayerGameFeatureFactory {
MultiPlayerGameFeatureFactory_EnsureInitialized()

    
    return this
}


func (this *MultiPlayerGameFeatureFactory) AddCommands(anyType any) {
}


var MultiPlayerGameFeatureFactory_classInit JavaClassInit
func MultiPlayerGameFeatureFactory_EnsureInitialized() {
MultiPlayerGameFeatureFactory_classInit.Ensure(func() {
MultiPlayerGameFeatureFactory_Instance = NewMultiPlayerGameFeatureFactory()
})
}
func MultiPlayerGameFeatureFactory_Instance_Access() **MultiPlayerGameFeatureFactory { MultiPlayerGameFeatureFactory_EnsureInitialized(); return &MultiPlayerGameFeatureFactory_Instance }
