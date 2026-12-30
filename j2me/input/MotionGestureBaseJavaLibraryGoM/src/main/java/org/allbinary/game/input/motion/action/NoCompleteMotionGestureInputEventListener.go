/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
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

type NoCompleteMotionGestureInputEventListener struct {
    CompleteMotionGestureInputEventListener
}

var NoCompleteMotionGestureInputEventListener_Instance *NoCompleteMotionGestureInputEventListener 


func NewNoCompleteMotionGestureInputEventListener() *NoCompleteMotionGestureInputEventListener {
javaObject := new(NoCompleteMotionGestureInputEventListener)
 return JavaInit_NewNoCompleteMotionGestureInputEventListener(javaObject, javaObject) }
func JavaInit_NewNoCompleteMotionGestureInputEventListener(this *NoCompleteMotionGestureInputEventListener, javaSelf any) *NoCompleteMotionGestureInputEventListener {
NoCompleteMotionGestureInputEventListener_EnsureInitialized()

    
    JavaInit_NewCompleteMotionGestureInputEventListener(&this.CompleteMotionGestureInputEventListener, javaSelf)
    return this
}


func (this *NoCompleteMotionGestureInputEventListener) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

        ForcedLogUtil_Log(EventStrings_GetInstance().PERFORMANCE_MESSAGE, this)
}


func (this *NoCompleteMotionGestureInputEventListener) OnCompleteMotionGestureInputEvent(completeMotionGestureInputEvent ICompleteMotionGestureInputEvent) {
completeMotionGestureInputEvent = JavaDesktopDynamic(completeMotionGestureInputEvent)

}


func NoCompleteMotionGestureInputEventListener_GetInstance() *NoCompleteMotionGestureInputEventListener {
NoCompleteMotionGestureInputEventListener_EnsureInitialized()

        return (*NoCompleteMotionGestureInputEventListener_Instance_Access())
}


var NoCompleteMotionGestureInputEventListener_classInit JavaClassInit
func NoCompleteMotionGestureInputEventListener_EnsureInitialized() {
NoCompleteMotionGestureInputEventListener_classInit.Ensure(func() {
NoCompleteMotionGestureInputEventListener_Instance = NewNoCompleteMotionGestureInputEventListener()
})
}
func NoCompleteMotionGestureInputEventListener_Instance_Access() **NoCompleteMotionGestureInputEventListener { NoCompleteMotionGestureInputEventListener_EnsureInitialized(); return &NoCompleteMotionGestureInputEventListener_Instance }
