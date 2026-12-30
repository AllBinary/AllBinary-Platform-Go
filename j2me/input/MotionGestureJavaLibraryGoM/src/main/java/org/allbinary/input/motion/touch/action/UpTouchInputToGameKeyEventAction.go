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

type UpTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var UpTouchInputToGameKeyEventAction_Instance any 


func UpTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
UpTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*UpTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*UpTouchInputToGameKeyEventAction_Instance_Access()) = NewUpTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*UpTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewUpTouchInputToGameKeyEventAction() *UpTouchInputToGameKeyEventAction {
javaObject := new(UpTouchInputToGameKeyEventAction)
 return JavaInit_NewUpTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewUpTouchInputToGameKeyEventAction(this *UpTouchInputToGameKeyEventAction, javaSelf any) *UpTouchInputToGameKeyEventAction {
UpTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Up Action", TouchMotionGestureFactory_GetInstance().UP, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var UpTouchInputToGameKeyEventAction_classInit JavaClassInit
func UpTouchInputToGameKeyEventAction_EnsureInitialized() {
UpTouchInputToGameKeyEventAction_classInit.Ensure(func() {
UpTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func UpTouchInputToGameKeyEventAction_Instance_Access() *any { UpTouchInputToGameKeyEventAction_EnsureInitialized(); return &UpTouchInputToGameKeyEventAction_Instance }
