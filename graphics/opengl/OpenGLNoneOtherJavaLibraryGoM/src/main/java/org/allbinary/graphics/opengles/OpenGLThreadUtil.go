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

type OpenGLThreadUtil struct {
}

var OpenGLThreadUtil_Instance *OpenGLThreadUtil 

func NewOpenGLThreadUtil() *OpenGLThreadUtil {
javaObject := new(OpenGLThreadUtil)
 return JavaInit_NewOpenGLThreadUtil(javaObject, javaObject) }
func JavaInit_NewOpenGLThreadUtil(this *OpenGLThreadUtil, javaSelf any) *OpenGLThreadUtil {
OpenGLThreadUtil_EnsureInitialized()

    
    return this
}


func OpenGLThreadUtil_GetInstance() *OpenGLThreadUtil {
OpenGLThreadUtil_EnsureInitialized()

        return (*OpenGLThreadUtil_Instance_Access())
}


func (this *OpenGLThreadUtil) Set(glSurfaceView any) {
}


func (this *OpenGLThreadUtil) OnPause() {
}


func (this *OpenGLThreadUtil) OnResume() {
}


var OpenGLThreadUtil_classInit JavaClassInit
func OpenGLThreadUtil_EnsureInitialized() {
OpenGLThreadUtil_classInit.Ensure(func() {
OpenGLThreadUtil_Instance = NewOpenGLThreadUtil()
})
}
func OpenGLThreadUtil_Instance_Access() **OpenGLThreadUtil { OpenGLThreadUtil_EnsureInitialized(); return &OpenGLThreadUtil_Instance }
