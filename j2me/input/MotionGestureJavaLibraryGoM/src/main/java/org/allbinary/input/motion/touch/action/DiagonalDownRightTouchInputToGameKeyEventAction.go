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

type DiagonalDownRightTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var DiagonalDownRightTouchInputToGameKeyEventAction_Instance any 


func DiagonalDownRightTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
DiagonalDownRightTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*DiagonalDownRightTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*DiagonalDownRightTouchInputToGameKeyEventAction_Instance_Access()) = NewDiagonalDownRightTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*DiagonalDownRightTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewDiagonalDownRightTouchInputToGameKeyEventAction() *DiagonalDownRightTouchInputToGameKeyEventAction {
javaObject := new(DiagonalDownRightTouchInputToGameKeyEventAction)
 return JavaInit_NewDiagonalDownRightTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewDiagonalDownRightTouchInputToGameKeyEventAction(this *DiagonalDownRightTouchInputToGameKeyEventAction, javaSelf any) *DiagonalDownRightTouchInputToGameKeyEventAction {
DiagonalDownRightTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Diagonal Down Right Action", TouchMotionGestureFactory_GetInstance().DIAGONAL_DOWN_RIGHT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var DiagonalDownRightTouchInputToGameKeyEventAction_classInit JavaClassInit
func DiagonalDownRightTouchInputToGameKeyEventAction_EnsureInitialized() {
DiagonalDownRightTouchInputToGameKeyEventAction_classInit.Ensure(func() {
DiagonalDownRightTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func DiagonalDownRightTouchInputToGameKeyEventAction_Instance_Access() *any { DiagonalDownRightTouchInputToGameKeyEventAction_EnsureInitialized(); return &DiagonalDownRightTouchInputToGameKeyEventAction_Instance }
