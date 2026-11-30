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

func init() { Java_RegisterClassName(reflect.TypeOf((*EclipseResource)(nil)).Elem(), "org.eclipse.swt.graphics.Resource") }

func init() { Java_RegisterClassConstructor(reflect.TypeOf((*EclipseResource)(nil)).Elem(), func() any { return NewEclipseResource() }) }

type EclipseResource struct {
    JavaSelf any
}

// The Java class EclipseResource has subclasses so its variables are this interface
type IEclipseResource interface {
    EclipseResource_() *EclipseResource
    Dispose()
    IsDisposed() bool
}

func (this *EclipseResource) EclipseResource_() *EclipseResource {
    return this
}


func NewEclipseResource() *EclipseResource {
    this, jfresh := JavaConstructTarget[EclipseResource]()
    if jfresh { this.JavaSelf = this }
    return this
}


func (this *EclipseResource) Dispose() {
}


func (this *EclipseResource) IsDisposed() bool {
        return false
}

