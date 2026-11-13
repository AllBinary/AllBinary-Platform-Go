/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2002 AllBinary 
 *  
 * By agreeing to this license you and any business entity you represent are 
 * legally bound to the AllBinary Open License Version 1 legal agreement. 
 *  
 * You may obtain the AllBinary Open License Version 1 legal agreement from 
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
 *  
 * Created By: Travis Berthelot  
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

type LocalPlayerBuildingEventHandler struct {
    BasicEventHandler
}

var LocalPlayerBuildingEventHandler_EventHandler *LocalPlayerBuildingEventHandler = NewLocalPlayerBuildingEventHandler()


func NewLocalPlayerBuildingEventHandler() *LocalPlayerBuildingEventHandler {
    this := &LocalPlayerBuildingEventHandler{}
    this.BasicEventHandler = *NewBasicEventHandler()
    return this
}


func LocalPlayerBuildingEventHandler_GetInstance() *LocalPlayerBuildingEventHandler {
        return LocalPlayerBuildingEventHandler_EventHandler
}


// throws Exception
func (this *LocalPlayerBuildingEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
        var buildingEventListenerInterface BuildingEventListenerInterface = (func() BuildingEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero BuildingEventListenerInterface; return zero }; return value.(BuildingEventListenerInterface) }()); _ = buildingEventListenerInterface
        buildingEventListenerInterface.OnBuildingEvent(func() *RTSLayerEvent { value := any(eventObject); if value == nil { var zero *RTSLayerEvent; return zero }; return value.(*RTSLayerEvent) }())
}

