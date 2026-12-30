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

type NullIndexedAnimation struct {
javaDesktopSelf any

    IndexedAnimation
}

// The Java class NullIndexedAnimation has subclasses so its variables are this interface
type INullIndexedAnimation interface {
    IIndexedAnimation
    NullIndexedAnimation_() *NullIndexedAnimation
    GetAnimationSize() int
}

func (this *NullIndexedAnimation) NullIndexedAnimation_() *NullIndexedAnimation {
    return this
}



func NewNullIndexedAnimation(animationBehavior IAnimationBehavior) *NullIndexedAnimation {
animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(NullIndexedAnimation)
 return JavaInit_NewNullIndexedAnimation(javaObject, javaObject, animationBehavior) }
func JavaInit_NewNullIndexedAnimation(this *NullIndexedAnimation, javaSelf any, animationBehavior IAnimationBehavior) *NullIndexedAnimation {
this.javaDesktopSelf = javaSelf

animationBehavior = JavaDesktopDynamic(animationBehavior)

    
        JavaInit_NewIndexedAnimation(&this.IndexedAnimation, javaSelf, animationBehavior)
    return this
}


// throws Exception
func (this *NullIndexedAnimation) GetAnimationSize() int {
        return 0
}


func (this *NullIndexedAnimation) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *NullIndexedAnimation) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
