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

type TrackingEventHandler struct {
    BasicEventHandler
}

var TrackingEventHandler_Instance *TrackingEventHandler 


func TrackingEventHandler_GetInstance() *TrackingEventHandler {
TrackingEventHandler_EnsureInitialized()

        return (*TrackingEventHandler_Instance_Access())
}


func NewTrackingEventHandler() *TrackingEventHandler {
javaObject := new(TrackingEventHandler)
 return JavaInit_NewTrackingEventHandler(javaObject, javaObject) }
func JavaInit_NewTrackingEventHandler(this *TrackingEventHandler, javaSelf any) *TrackingEventHandler {
TrackingEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


// throws Exception
func (this *TrackingEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var trackingEventListenerInterface TrackingEventListenerInterface = func() TrackingEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero TrackingEventListenerInterface; return zero }; return value.(TrackingEventListenerInterface) }(); _ = trackingEventListenerInterface
        trackingEventListenerInterface.OnMovement(func() *TrackingEvent { value := any(eventObject); if value == nil { var zero *TrackingEvent; return zero }; return value.(*TrackingEvent) }())
}

var TrackingEventHandler_classInit JavaClassInit
func TrackingEventHandler_EnsureInitialized() {
TrackingEventHandler_classInit.Ensure(func() {
TrackingEventHandler_Instance = NewTrackingEventHandler()
})
}
func TrackingEventHandler_Instance_Access() **TrackingEventHandler { TrackingEventHandler_EnsureInitialized(); return &TrackingEventHandler_Instance }
