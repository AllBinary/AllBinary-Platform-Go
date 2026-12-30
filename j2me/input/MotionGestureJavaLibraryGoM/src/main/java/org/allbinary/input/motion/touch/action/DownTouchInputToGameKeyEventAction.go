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

type DownTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var DownTouchInputToGameKeyEventAction_Instance any 


func DownTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
DownTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*DownTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*DownTouchInputToGameKeyEventAction_Instance_Access()) = NewDownTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*DownTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewDownTouchInputToGameKeyEventAction() *DownTouchInputToGameKeyEventAction {
javaObject := new(DownTouchInputToGameKeyEventAction)
 return JavaInit_NewDownTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewDownTouchInputToGameKeyEventAction(this *DownTouchInputToGameKeyEventAction, javaSelf any) *DownTouchInputToGameKeyEventAction {
DownTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Down Action", TouchMotionGestureFactory_GetInstance().DOWN, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var DownTouchInputToGameKeyEventAction_classInit JavaClassInit
func DownTouchInputToGameKeyEventAction_EnsureInitialized() {
DownTouchInputToGameKeyEventAction_classInit.Ensure(func() {
DownTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func DownTouchInputToGameKeyEventAction_Instance_Access() *any { DownTouchInputToGameKeyEventAction_EnsureInitialized(); return &DownTouchInputToGameKeyEventAction_Instance }
