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

type InputMappingEventHandler struct {
    BasicEventHandler
}

var InputMappingEventHandler_GameKeyEventHandler *InputMappingEventHandler 


func NewInputMappingEventHandler() *InputMappingEventHandler {
javaObject := new(InputMappingEventHandler)
 return JavaInit_NewInputMappingEventHandler(javaObject, javaObject) }
func JavaInit_NewInputMappingEventHandler(this *InputMappingEventHandler, javaSelf any) *InputMappingEventHandler {
InputMappingEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


func InputMappingEventHandler_GetInstance() *InputMappingEventHandler {
InputMappingEventHandler_EnsureInitialized()

        return (*InputMappingEventHandler_GameKeyEventHandler_Access())
}


// throws Exception
func (this *InputMappingEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var inputMappingEventListenerInterface InputMappingEventListenerInterface = func() InputMappingEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero InputMappingEventListenerInterface; return zero }; return value.(InputMappingEventListenerInterface) }(); _ = inputMappingEventListenerInterface
        inputMappingEventListenerInterface.OnInputMappingEvent(func() *InputMappingEvent { value := any(eventObject); if value == nil { var zero *InputMappingEvent; return zero }; return value.(*InputMappingEvent) }())
}


var InputMappingEventHandler_classInit JavaClassInit
func InputMappingEventHandler_EnsureInitialized() {
InputMappingEventHandler_classInit.Ensure(func() {
InputMappingEventHandler_GameKeyEventHandler = NewInputMappingEventHandler()
})
}
func InputMappingEventHandler_GameKeyEventHandler_Access() **InputMappingEventHandler { InputMappingEventHandler_EnsureInitialized(); return &InputMappingEventHandler_GameKeyEventHandler }
