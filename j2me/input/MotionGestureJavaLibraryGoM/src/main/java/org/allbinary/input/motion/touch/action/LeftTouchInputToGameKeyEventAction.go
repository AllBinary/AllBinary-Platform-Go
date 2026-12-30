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

type LeftTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var LeftTouchInputToGameKeyEventAction_Instance any 


func LeftTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
LeftTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*LeftTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*LeftTouchInputToGameKeyEventAction_Instance_Access()) = NewLeftTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*LeftTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewLeftTouchInputToGameKeyEventAction() *LeftTouchInputToGameKeyEventAction {
javaObject := new(LeftTouchInputToGameKeyEventAction)
 return JavaInit_NewLeftTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewLeftTouchInputToGameKeyEventAction(this *LeftTouchInputToGameKeyEventAction, javaSelf any) *LeftTouchInputToGameKeyEventAction {
LeftTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Left Action", TouchMotionGestureFactory_GetInstance().LEFT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var LeftTouchInputToGameKeyEventAction_classInit JavaClassInit
func LeftTouchInputToGameKeyEventAction_EnsureInitialized() {
LeftTouchInputToGameKeyEventAction_classInit.Ensure(func() {
LeftTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func LeftTouchInputToGameKeyEventAction_Instance_Access() *any { LeftTouchInputToGameKeyEventAction_EnsureInitialized(); return &LeftTouchInputToGameKeyEventAction_Instance }
