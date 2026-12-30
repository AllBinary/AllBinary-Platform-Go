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

type NullOpenGLProcessorFactory struct {
}

var NullOpenGLProcessorFactory_Instance IOpenGLProcessor 

func NewNullOpenGLProcessorFactory() *NullOpenGLProcessorFactory {
javaObject := new(NullOpenGLProcessorFactory)
 return JavaInit_NewNullOpenGLProcessorFactory(javaObject, javaObject) }
func JavaInit_NewNullOpenGLProcessorFactory(this *NullOpenGLProcessorFactory, javaSelf any) *NullOpenGLProcessorFactory {
NullOpenGLProcessorFactory_EnsureInitialized()

    
    return this
}


func NullOpenGLProcessorFactory_GetInstance() IOpenGLProcessor {
NullOpenGLProcessorFactory_EnsureInitialized()

        return (*NullOpenGLProcessorFactory_Instance_Access())
}


var NullOpenGLProcessorFactory_classInit JavaClassInit
func NullOpenGLProcessorFactory_EnsureInitialized() {
NullOpenGLProcessorFactory_classInit.Ensure(func() {
NullOpenGLProcessorFactory_Instance = NewOpenGLProcessor()
})
}
func NullOpenGLProcessorFactory_Instance_Access() *IOpenGLProcessor { NullOpenGLProcessorFactory_EnsureInitialized(); return &NullOpenGLProcessorFactory_Instance }
