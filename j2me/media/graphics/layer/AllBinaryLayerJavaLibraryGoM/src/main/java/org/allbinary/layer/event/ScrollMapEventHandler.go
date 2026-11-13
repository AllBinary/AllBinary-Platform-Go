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

type ScrollMapEventHandler struct {
    BasicEventHandler
}

var ScrollMapEventHandler_SINGLETON *ScrollMapEventHandler = NewScrollMapEventHandler()


func NewScrollMapEventHandler() *ScrollMapEventHandler {
    this := &ScrollMapEventHandler{}
    this.BasicEventHandler = *NewBasicEventHandler()
    return this
}


func ScrollMapEventHandler_GetInstance() *ScrollMapEventHandler {
        return ScrollMapEventHandler_SINGLETON
}


// throws Exception
func (this *ScrollMapEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
        var scrollMapEventListenerInterface ScrollMapEventListenerInterface = (func() ScrollMapEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero ScrollMapEventListenerInterface; return zero }; return value.(ScrollMapEventListenerInterface) }()); _ = scrollMapEventListenerInterface
        scrollMapEventListenerInterface.OnMoveEvent(func() *ScrollMapEvent { value := any(eventObject); if value == nil { var zero *ScrollMapEvent; return zero }; return value.(*ScrollMapEvent) }())
}

