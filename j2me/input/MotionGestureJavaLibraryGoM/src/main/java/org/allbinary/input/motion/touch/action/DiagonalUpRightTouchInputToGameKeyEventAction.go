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

type DiagonalUpRightTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var DiagonalUpRightTouchInputToGameKeyEventAction_Instance any 


func DiagonalUpRightTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
DiagonalUpRightTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*DiagonalUpRightTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*DiagonalUpRightTouchInputToGameKeyEventAction_Instance_Access()) = NewDiagonalUpRightTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*DiagonalUpRightTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewDiagonalUpRightTouchInputToGameKeyEventAction() *DiagonalUpRightTouchInputToGameKeyEventAction {
javaObject := new(DiagonalUpRightTouchInputToGameKeyEventAction)
 return JavaInit_NewDiagonalUpRightTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewDiagonalUpRightTouchInputToGameKeyEventAction(this *DiagonalUpRightTouchInputToGameKeyEventAction, javaSelf any) *DiagonalUpRightTouchInputToGameKeyEventAction {
DiagonalUpRightTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Diagonal Up Right Action", TouchMotionGestureFactory_GetInstance().DIAGONAL_UP_RIGHT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var DiagonalUpRightTouchInputToGameKeyEventAction_classInit JavaClassInit
func DiagonalUpRightTouchInputToGameKeyEventAction_EnsureInitialized() {
DiagonalUpRightTouchInputToGameKeyEventAction_classInit.Ensure(func() {
DiagonalUpRightTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func DiagonalUpRightTouchInputToGameKeyEventAction_Instance_Access() *any { DiagonalUpRightTouchInputToGameKeyEventAction_EnsureInitialized(); return &DiagonalUpRightTouchInputToGameKeyEventAction_Instance }
