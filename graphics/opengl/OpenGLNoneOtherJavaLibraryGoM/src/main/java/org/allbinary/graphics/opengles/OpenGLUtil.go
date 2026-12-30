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

type OpenGLUtil struct {
}

var OpenGLUtil_Instance *OpenGLUtil 

func NewOpenGLUtil() *OpenGLUtil {
javaObject := new(OpenGLUtil)
 return JavaInit_NewOpenGLUtil(javaObject, javaObject) }
func JavaInit_NewOpenGLUtil(this *OpenGLUtil, javaSelf any) *OpenGLUtil {
OpenGLUtil_EnsureInitialized()

    
    return this
}


func OpenGLUtil_GetInstance() *OpenGLUtil {
OpenGLUtil_EnsureInitialized()

        return (*OpenGLUtil_Instance_Access())
}


func (this *OpenGLUtil) AddImage(image IImage) IImage {
image = JavaDesktopDynamic(image)

        return image
}


func (this *OpenGLUtil) Clear() {
}


func (this *OpenGLUtil) AddRunnable(runnable Runnable) {
}


var OpenGLUtil_classInit JavaClassInit
func OpenGLUtil_EnsureInitialized() {
OpenGLUtil_classInit.Ensure(func() {
OpenGLUtil_Instance = NewOpenGLUtil()
})
}
func OpenGLUtil_Instance_Access() **OpenGLUtil { OpenGLUtil_EnsureInitialized(); return &OpenGLUtil_Instance }
