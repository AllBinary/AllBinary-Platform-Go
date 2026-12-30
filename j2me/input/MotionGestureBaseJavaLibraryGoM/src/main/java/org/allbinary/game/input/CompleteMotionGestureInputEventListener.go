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

type CompleteMotionGestureInputEventListener struct {
javaDesktopSelf any

}

// Implements CompleteMotionGestureInputEventListenerInterface

// The Java class CompleteMotionGestureInputEventListener has subclasses so its variables are this interface
type ICompleteMotionGestureInputEventListener interface {
    CompleteMotionGestureInputEventListener_() *CompleteMotionGestureInputEventListener
    OnEvent(eventObject IAllBinaryEventObject)
    OnCompleteMotionGestureInputEvent(completeMotionGestureInputEvent ICompleteMotionGestureInputEvent)
}

func (this *CompleteMotionGestureInputEventListener) CompleteMotionGestureInputEventListener_() *CompleteMotionGestureInputEventListener {
    return this
}


func NewCompleteMotionGestureInputEventListener() *CompleteMotionGestureInputEventListener {
javaObject := new(CompleteMotionGestureInputEventListener)
 return JavaInit_NewCompleteMotionGestureInputEventListener(javaObject, javaObject) }
func JavaInit_NewCompleteMotionGestureInputEventListener(this *CompleteMotionGestureInputEventListener, javaSelf any) *CompleteMotionGestureInputEventListener {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *CompleteMotionGestureInputEventListener) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

}


func (this *CompleteMotionGestureInputEventListener) OnCompleteMotionGestureInputEvent(completeMotionGestureInputEvent ICompleteMotionGestureInputEvent) {
completeMotionGestureInputEvent = JavaDesktopDynamic(completeMotionGestureInputEvent)

}


func (this *CompleteMotionGestureInputEventListener) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CompleteMotionGestureInputEventListener) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
