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

type GameInitializedEventHandler struct {
    BasicEventHandler
}

var GameInitializedEventHandler_GameKeyEventHandler *GameInitializedEventHandler = NewGameInitializedEventHandler()


func NewGameInitializedEventHandler() *GameInitializedEventHandler {
    this := &GameInitializedEventHandler{}
    this.BasicEventHandler = *NewBasicEventHandler()
    return this
}


func GameInitializedEventHandler_GetInstance() *GameInitializedEventHandler {
        return GameInitializedEventHandler_GameKeyEventHandler
}


// throws Exception
func (this *GameInitializedEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
        var gameInitializedListenerInterface GameInitializedListenerInterface = (func() GameInitializedListenerInterface { value := any(eventListenerInterface); if value == nil { var zero GameInitializedListenerInterface; return zero }; return value.(GameInitializedListenerInterface) }()); _ = gameInitializedListenerInterface
        gameInitializedListenerInterface.OnGameInitialized(func() *GameInitializedEvent { value := any(eventObject); if value == nil { var zero *GameInitializedEvent; return zero }; return value.(*GameInitializedEvent) }())
}

