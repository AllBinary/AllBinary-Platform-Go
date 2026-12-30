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

type DemoGameMidletEventHandler struct {
    BasicEventHandler
}

var DemoGameMidletEventHandler_GameKeyEventHandler *DemoGameMidletEventHandler 


func NewDemoGameMidletEventHandler() *DemoGameMidletEventHandler {
javaObject := new(DemoGameMidletEventHandler)
 return JavaInit_NewDemoGameMidletEventHandler(javaObject, javaObject) }
func JavaInit_NewDemoGameMidletEventHandler(this *DemoGameMidletEventHandler, javaSelf any) *DemoGameMidletEventHandler {
DemoGameMidletEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


func DemoGameMidletEventHandler_GetInstance() *DemoGameMidletEventHandler {
DemoGameMidletEventHandler_EnsureInitialized()

        return (*DemoGameMidletEventHandler_GameKeyEventHandler_Access())
}


// throws Exception
func (this *DemoGameMidletEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var demoGameMidletEventListener DemoGameMidletEventListener = func() DemoGameMidletEventListener { value := any(eventListenerInterface); if value == nil { var zero DemoGameMidletEventListener; return zero }; return value.(DemoGameMidletEventListener) }(); _ = demoGameMidletEventListener
        demoGameMidletEventListener.OnDemoGameMidletEvent(func() *DemoGameMidletEvent { value := any(eventObject); if value == nil { var zero *DemoGameMidletEvent; return zero }; return value.(*DemoGameMidletEvent) }())
}

var DemoGameMidletEventHandler_classInit JavaClassInit
func DemoGameMidletEventHandler_EnsureInitialized() {
DemoGameMidletEventHandler_classInit.Ensure(func() {
DemoGameMidletEventHandler_GameKeyEventHandler = NewDemoGameMidletEventHandler()
})
}
func DemoGameMidletEventHandler_GameKeyEventHandler_Access() **DemoGameMidletEventHandler { DemoGameMidletEventHandler_EnsureInitialized(); return &DemoGameMidletEventHandler_GameKeyEventHandler }
