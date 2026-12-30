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

//J2MEForJ2ME
type NullDisplayable struct {
    Canvas
    BaseGameStatistics IBaseGameStatistics
}

var NullDisplayable_SINGLETON *NullDisplayable 

func (this *NullDisplayable) initFields() {
    this.BaseGameStatistics = GameStatisticsFactory_GetInstance()
}


func NullDisplayable_GetInstance() *NullDisplayable {
NullDisplayable_EnsureInitialized()

        return (*NullDisplayable_SINGLETON_Access())
}


func NewNullDisplayable() *NullDisplayable {
javaObject := new(NullDisplayable)
 return JavaInit_NewNullDisplayable(javaObject, javaObject) }
func JavaInit_NewNullDisplayable(this *NullDisplayable, javaSelf any) *NullDisplayable {
NullDisplayable_EnsureInitialized()

    
    JavaInit_NewCanvas(&this.Canvas, javaSelf)
    this.initFields()
    return this
}


func (this *NullDisplayable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.BaseGameStatistics.NextRefresh()
}


var NullDisplayable_classInit JavaClassInit
func NullDisplayable_EnsureInitialized() {
NullDisplayable_classInit.Ensure(func() {
NullDisplayable_SINGLETON = NewNullDisplayable()
})
}
func NullDisplayable_SINGLETON_Access() **NullDisplayable { NullDisplayable_EnsureInitialized(); return &NullDisplayable_SINGLETON }
