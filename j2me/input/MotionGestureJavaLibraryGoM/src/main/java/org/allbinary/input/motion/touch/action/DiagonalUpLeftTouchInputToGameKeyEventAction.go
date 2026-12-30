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

type DiagonalUpLeftTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var DiagonalUpLeftTouchInputToGameKeyEventAction_Instance any 


func DiagonalUpLeftTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
DiagonalUpLeftTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*DiagonalUpLeftTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*DiagonalUpLeftTouchInputToGameKeyEventAction_Instance_Access()) = NewDiagonalUpLeftTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*DiagonalUpLeftTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewDiagonalUpLeftTouchInputToGameKeyEventAction() *DiagonalUpLeftTouchInputToGameKeyEventAction {
javaObject := new(DiagonalUpLeftTouchInputToGameKeyEventAction)
 return JavaInit_NewDiagonalUpLeftTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewDiagonalUpLeftTouchInputToGameKeyEventAction(this *DiagonalUpLeftTouchInputToGameKeyEventAction, javaSelf any) *DiagonalUpLeftTouchInputToGameKeyEventAction {
DiagonalUpLeftTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Diagonal Up Left Action", TouchMotionGestureFactory_GetInstance().DIAGONAL_UP_LEFT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var DiagonalUpLeftTouchInputToGameKeyEventAction_classInit JavaClassInit
func DiagonalUpLeftTouchInputToGameKeyEventAction_EnsureInitialized() {
DiagonalUpLeftTouchInputToGameKeyEventAction_classInit.Ensure(func() {
DiagonalUpLeftTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func DiagonalUpLeftTouchInputToGameKeyEventAction_Instance_Access() *any { DiagonalUpLeftTouchInputToGameKeyEventAction_EnsureInitialized(); return &DiagonalUpLeftTouchInputToGameKeyEventAction_Instance }
