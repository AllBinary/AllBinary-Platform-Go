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

// Shares image operations between the SWT and OpenGL implementations. 
type SwtOpenGLESImageBridge struct {
}



func NewSwtOpenGLESImageBridge() *SwtOpenGLESImageBridge {
javaObject := new(SwtOpenGLESImageBridge)
 return JavaInit_NewSwtOpenGLESImageBridge(javaObject, javaObject) }
func JavaInit_NewSwtOpenGLESImageBridge(this *SwtOpenGLESImageBridge, javaSelf any) *SwtOpenGLESImageBridge {
    
    return this
}


func SwtOpenGLESImageBridge_AddImage(util *OpenGLUtil, image IImage) IImage {
image = JavaDesktopDynamic(image)

        return util.AddImage(image)
}


func SwtOpenGLESImageBridge_IsCustomScaling(util *OpenGLESImageExclusionUtil, image IImage) bool {
image = JavaDesktopDynamic(image)

        return util.IsCustomScaling(image)
}


func SwtOpenGLESImageBridge_GetOpenGLESImage(image IImage) IOpenGLESImage {
image = JavaDesktopDynamic(image)

        return func() IOpenGLESImage { value := any(image); if value == nil { var zero IOpenGLESImage; return zero }; return value.(IOpenGLESImage) }()
}


func SwtOpenGLESImageBridge_GetBitmapImage(image IOpenGLESImage) IImage {
image = JavaDesktopDynamic(image)

        return image.OpenGLESImage_().OpenGLBitmap.GetImage()
}


func SwtOpenGLESImageBridge_AsImage(image IOpenGLESImage) IImage {
image = JavaDesktopDynamic(image)

        return image
}
