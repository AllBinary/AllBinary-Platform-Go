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

type DiagonalDownLeftTouchInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var DiagonalDownLeftTouchInputToGameKeyEventAction_Instance any 


func DiagonalDownLeftTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
DiagonalDownLeftTouchInputToGameKeyEventAction_EnsureInitialized()

        if (*DiagonalDownLeftTouchInputToGameKeyEventAction_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*DiagonalDownLeftTouchInputToGameKeyEventAction_Instance_Access()) = NewDiagonalDownLeftTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any((*DiagonalDownLeftTouchInputToGameKeyEventAction_Instance_Access())); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewDiagonalDownLeftTouchInputToGameKeyEventAction() *DiagonalDownLeftTouchInputToGameKeyEventAction {
javaObject := new(DiagonalDownLeftTouchInputToGameKeyEventAction)
 return JavaInit_NewDiagonalDownLeftTouchInputToGameKeyEventAction(javaObject, javaObject) }
func JavaInit_NewDiagonalDownLeftTouchInputToGameKeyEventAction(this *DiagonalDownLeftTouchInputToGameKeyEventAction, javaSelf any) *DiagonalDownLeftTouchInputToGameKeyEventAction {
DiagonalDownLeftTouchInputToGameKeyEventAction_EnsureInitialized()

    
        JavaInit_NewGameKeyCompleteMotionGestureInputEvent(&this.GameKeyCompleteMotionGestureInputEvent, javaSelf, "Diagonal Down Left Action", TouchMotionGestureFactory_GetInstance().DIAGONAL_DOWN_LEFT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

var DiagonalDownLeftTouchInputToGameKeyEventAction_classInit JavaClassInit
func DiagonalDownLeftTouchInputToGameKeyEventAction_EnsureInitialized() {
DiagonalDownLeftTouchInputToGameKeyEventAction_classInit.Ensure(func() {
DiagonalDownLeftTouchInputToGameKeyEventAction_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func DiagonalDownLeftTouchInputToGameKeyEventAction_Instance_Access() *any { DiagonalDownLeftTouchInputToGameKeyEventAction_EnsureInitialized(); return &DiagonalDownLeftTouchInputToGameKeyEventAction_Instance }
