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

type MovedMotionGesturesHandler struct {
    BasicEventHandler
}

var MovedMotionGesturesHandler_SINGLETON *MovedMotionGesturesHandler 


func MovedMotionGesturesHandler_GetInstance() *MovedMotionGesturesHandler {
MovedMotionGesturesHandler_EnsureInitialized()

        return (*MovedMotionGesturesHandler_SINGLETON_Access())
}


func NewMovedMotionGesturesHandler() *MovedMotionGesturesHandler {
javaObject := new(MovedMotionGesturesHandler)
 return JavaInit_NewMovedMotionGesturesHandler(javaObject, javaObject) }
func JavaInit_NewMovedMotionGesturesHandler(this *MovedMotionGesturesHandler, javaSelf any) *MovedMotionGesturesHandler {
MovedMotionGesturesHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


// throws Exception
func (this *MovedMotionGesturesHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var baseMotionGestureEventListener BaseMotionGestureEventListener = func() BaseMotionGestureEventListener { value := any(eventListenerInterface); if value == nil { var zero BaseMotionGestureEventListener; return zero }; return value.(BaseMotionGestureEventListener) }(); _ = baseMotionGestureEventListener
        baseMotionGestureEventListener.OnMotionGestureEvent(func() *MotionGestureEvent { value := any(eventObject); if value == nil { var zero *MotionGestureEvent; return zero }; return value.(*MotionGestureEvent) }())
}


var MovedMotionGesturesHandler_classInit JavaClassInit
func MovedMotionGesturesHandler_EnsureInitialized() {
MovedMotionGesturesHandler_classInit.Ensure(func() {
MovedMotionGesturesHandler_SINGLETON = NewMovedMotionGesturesHandler()
})
}
func MovedMotionGesturesHandler_SINGLETON_Access() **MovedMotionGesturesHandler { MovedMotionGesturesHandler_EnsureInitialized(); return &MovedMotionGesturesHandler_SINGLETON }
