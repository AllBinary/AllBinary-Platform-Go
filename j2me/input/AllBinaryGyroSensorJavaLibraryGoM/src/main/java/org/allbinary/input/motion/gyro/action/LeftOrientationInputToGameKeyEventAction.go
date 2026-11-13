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

type LeftOrientationInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var LeftOrientationInputToGameKeyEventAction_Instance any = NullUtil_GetInstance().NULL_OBJECT


func LeftOrientationInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
        if LeftOrientationInputToGameKeyEventAction_Instance == NullUtil_GetInstance().NULL_OBJECT {
            LeftOrientationInputToGameKeyEventAction_Instance = NewLeftOrientationInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any(LeftOrientationInputToGameKeyEventAction_Instance); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewLeftOrientationInputToGameKeyEventAction() *LeftOrientationInputToGameKeyEventAction {
    this := &LeftOrientationInputToGameKeyEventAction{}
        this.GameKeyCompleteMotionGestureInputEvent = *NewGameKeyCompleteMotionGestureInputEvent("Left Action", OrientationMotionGestureFactory_GetInstance().LEFT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

