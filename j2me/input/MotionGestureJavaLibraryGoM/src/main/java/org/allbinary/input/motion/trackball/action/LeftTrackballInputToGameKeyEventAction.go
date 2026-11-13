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

type LeftTrackballInputToGameKeyEventAction struct {
    GameKeyCompleteMotionGestureInputEvent
}

var LeftTrackballInputToGameKeyEventAction_Instance any = NullUtil_GetInstance().NULL_OBJECT


func LeftTrackballInputToGameKeyEventAction_GetInstance() IGameKeyCompleteMotionGestureInputEvent {
        if LeftTrackballInputToGameKeyEventAction_Instance == NullUtil_GetInstance().NULL_OBJECT {
            LeftTrackballInputToGameKeyEventAction_Instance = NewLeftTrackballInputToGameKeyEventAction()
        }
        return func() IGameKeyCompleteMotionGestureInputEvent { value := any(LeftTrackballInputToGameKeyEventAction_Instance); if value == nil { var zero IGameKeyCompleteMotionGestureInputEvent; return zero }; return value.(IGameKeyCompleteMotionGestureInputEvent) }()
}


func NewLeftTrackballInputToGameKeyEventAction() *LeftTrackballInputToGameKeyEventAction {
    this := &LeftTrackballInputToGameKeyEventAction{}
        this.GameKeyCompleteMotionGestureInputEvent = *NewGameKeyCompleteMotionGestureInputEvent("Left Action", TrackballMotionGestureFactory_GetInstance().LEFT, PlatformInputMappingFactory_GetInstance().GetPersistentInputMappingInstance().GetInputMapping())
    return this
}

