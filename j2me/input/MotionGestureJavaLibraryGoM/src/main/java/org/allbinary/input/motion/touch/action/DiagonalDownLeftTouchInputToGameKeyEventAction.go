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

var DiagonalDownLeftTouchInputToGameKeyEventAction_Instance any = NullUtil_GetInstance().NULL_OBJECT


func DiagonalDownLeftTouchInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
        if DiagonalDownLeftTouchInputToGameKeyEventAction_Instance == NullUtil_GetInstance().NULL_OBJECT {
            DiagonalDownLeftTouchInputToGameKeyEventAction_Instance = NewDiagonalDownLeftTouchInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any(DiagonalDownLeftTouchInputToGameKeyEventAction_Instance); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewDiagonalDownLeftTouchInputToGameKeyEventAction() *DiagonalDownLeftTouchInputToGameKeyEventAction {
    this := &DiagonalDownLeftTouchInputToGameKeyEventAction{}
        this.GameKeyCompleteMotionGestureInputEvent = *NewGameKeyCompleteMotionGestureInputEvent("Diagonal Down Left Action", TouchMotionGestureFactory_GetInstance().DIAGONAL_DOWN_LEFT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

