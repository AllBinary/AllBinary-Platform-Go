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

type OpenGLBitmapFactory struct {
    PlatformBitmapBaseFactory
    ARGB_8888 *OpenGLBitmapConfig
}

var OpenGLBitmapFactory_Instance *OpenGLBitmapFactory 

func (this *OpenGLBitmapFactory) initFields() {
    this.ARGB_8888 = NewOpenGLBitmapConfig(NullUtil_GetInstance().NULL_OBJECT)
}

func NewOpenGLBitmapFactory() *OpenGLBitmapFactory {
javaObject := new(OpenGLBitmapFactory)
 return JavaInit_NewOpenGLBitmapFactory(javaObject, javaObject) }
func JavaInit_NewOpenGLBitmapFactory(this *OpenGLBitmapFactory, javaSelf any) *OpenGLBitmapFactory {
OpenGLBitmapFactory_EnsureInitialized()

    
    JavaInit_NewPlatformBitmapBaseFactory(&this.PlatformBitmapBaseFactory, javaSelf)
    this.initFields()
    return this
}


func OpenGLBitmapFactory_GetInstance() *OpenGLBitmapFactory {
OpenGLBitmapFactory_EnsureInitialized()

        return (*OpenGLBitmapFactory_Instance_Access())
}


func (this *OpenGLBitmapFactory) CreateBitmap_Java(width int, height int, config *OpenGLBitmapConfig) *OpenGLBitmap {
        return NewOpenGLBitmap(NullUtil_GetInstance().NULL_OBJECT)
}


// throws IOException
func (this *OpenGLBitmapFactory) DecodeStream(inputStream IInputStream) *OpenGLBitmap {
        return NewOpenGLBitmap(NullUtil_GetInstance().NULL_OBJECT)
}


func (this *OpenGLBitmapFactory) CreateBitmap(image IImage) IPlatformBitmapBase {
image = JavaDesktopDynamic(image)

        return NewOpenGLBitmap(NullUtil_GetInstance().NULL_OBJECT)
}


var OpenGLBitmapFactory_classInit JavaClassInit
func OpenGLBitmapFactory_EnsureInitialized() {
OpenGLBitmapFactory_classInit.Ensure(func() {
OpenGLBitmapFactory_Instance = NewOpenGLBitmapFactory()
})
}
func OpenGLBitmapFactory_Instance_Access() **OpenGLBitmapFactory { OpenGLBitmapFactory_EnsureInitialized(); return &OpenGLBitmapFactory_Instance }
