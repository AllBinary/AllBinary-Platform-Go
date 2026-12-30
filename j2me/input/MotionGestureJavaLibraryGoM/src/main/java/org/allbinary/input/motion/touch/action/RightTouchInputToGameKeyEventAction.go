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

type RightTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var RightTouchInputToGameKeyEventAction_Instance any 


func RightTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
RightTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*RightTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*RightTouchInputToGameKeyEventAction_Instance_Access()) = NewRightTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*RightTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewRightTouchInputToGameKeyEventAction() *RightTouchInputToGameKeyEventAction {
javaObject := new(RightTouchInputToGameKeyEventAction)
 return JavaInit_NewRightTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewRightTouchInputToGameKeyEventAction(this *RightTouchInputToGameKeyEventAction, javaSelf any) *RightTouchInputToGameKeyEventAction {
RightTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Right Action", TouchMotionGestureFactory_GetInstance().RIGHT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var RightTouchInputToGameKeyEventAction_classInit JavaClassInit
func RightTouchInputToGameKeyEventAction_EnsureInitialized() {
RightTouchInputToGameKeyEventAction_classInit.Ensure(func() {
RightTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func RightTouchInputToGameKeyEventAction_Instance_Access() *any { RightTouchInputToGameKeyEventAction_EnsureInitialized(); return &RightTouchInputToGameKeyEventAction_Instance }
