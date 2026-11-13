/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2006 AllBinary 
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

type WaypointEventHandlerFactory struct {
}

var WaypointEventHandlerFactory_EventHandlerArray []*WaypointEventHandler = []*WaypointEventHandler{NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler(), NewWaypointEventHandler()}

func NewWaypointEventHandlerFactory() *WaypointEventHandlerFactory {
    this := &WaypointEventHandlerFactory{}
    return this
}


func WaypointEventHandlerFactory_GetInstance(groupInterface *Group) *WaypointEventHandler {
        var groupId int = int(groupInterface.GetGroupId()); _ = groupId
        return WaypointEventHandlerFactory_EventHandlerArray[groupId]
}


func WaypointEventHandlerFactory_RemoveAll() {
        for index := int(len(WaypointEventHandlerFactory_EventHandlerArray) - 1); index >= 0; index-- {
            WaypointEventHandlerFactory_EventHandlerArray[index].RemoveAllListeners()
        }
}

