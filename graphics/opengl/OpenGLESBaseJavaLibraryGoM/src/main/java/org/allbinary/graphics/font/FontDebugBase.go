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

//OpenGLESBaseJavaLibrary
type FontDebugBase struct {
    SET_FONT string
}

// The Java class FontDebugBase has subclasses so its variables are this interface
type IFontDebugBase interface {
    FontDebugBase_() *FontDebugBase
    DebugMetrics(currentFont IFont, convertedTextSize float32, displayMetrics any, stringBuffer *StringMaker)
    DebugDpi(densityDpi int, stringBuffer *StringMaker)
    DebugDimension(currentFont IFont, convertedTextSize float32, longestDimensionTotalPixels int, stringBuffer *StringMaker)
}

func (this *FontDebugBase) FontDebugBase_() *FontDebugBase {
    return this
}

var FontDebugBase_InstanceBase IFontDebugBase 

func (this *FontDebugBase) initFields() {
    this.SET_FONT = "setFont"
}

func NewFontDebugBase() *FontDebugBase {
javaObject := new(FontDebugBase)
 return JavaInit_NewFontDebugBase(javaObject, javaObject) }
func JavaInit_NewFontDebugBase(this *FontDebugBase, javaSelf any) *FontDebugBase {
FontDebugBase_EnsureInitialized()

    
    this.initFields()
    return this
}


func FontDebugBase_GetInstance() IFontDebugBase {
FontDebugBase_EnsureInitialized()

        return (*FontDebugBase_InstanceBase_Access())
}


func (this *FontDebugBase) DebugMetrics(currentFont IFont, convertedTextSize float32, displayMetrics any, stringBuffer *StringMaker) {
currentFont = JavaDesktopDynamic(currentFont)

}


func (this *FontDebugBase) DebugDpi(densityDpi int, stringBuffer *StringMaker) {
}


func (this *FontDebugBase) DebugDimension(currentFont IFont, convertedTextSize float32, longestDimensionTotalPixels int, stringBuffer *StringMaker) {
currentFont = JavaDesktopDynamic(currentFont)

}


var FontDebugBase_classInit JavaClassInit
func FontDebugBase_EnsureInitialized() {
FontDebugBase_classInit.Ensure(func() {
FontDebugBase_InstanceBase = NewFontDebugBase()
})
}
func FontDebugBase_InstanceBase_Access() *IFontDebugBase { FontDebugBase_EnsureInitialized(); return &FontDebugBase_InstanceBase }
