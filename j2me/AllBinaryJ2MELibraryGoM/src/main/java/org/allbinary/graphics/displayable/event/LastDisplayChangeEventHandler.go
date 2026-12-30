/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type LastDisplayChangeEventHandler struct {
    BasicEventHandler
}

var LastDisplayChangeEventHandler_SINGLETON *LastDisplayChangeEventHandler 


func LastDisplayChangeEventHandler_GetInstance() *LastDisplayChangeEventHandler {
LastDisplayChangeEventHandler_EnsureInitialized()

        return (*LastDisplayChangeEventHandler_SINGLETON_Access())
}


func NewLastDisplayChangeEventHandler() *LastDisplayChangeEventHandler {
javaObject := new(LastDisplayChangeEventHandler)
 return JavaInit_NewLastDisplayChangeEventHandler(javaObject, javaObject) }
func JavaInit_NewLastDisplayChangeEventHandler(this *LastDisplayChangeEventHandler, javaSelf any) *LastDisplayChangeEventHandler {
LastDisplayChangeEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


// throws Exception
func (this *LastDisplayChangeEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var displayChangeEventListener DisplayChangeEventListener = (func() DisplayChangeEventListener { value := any(eventListenerInterface); if value == nil { var zero DisplayChangeEventListener; return zero }; return value.(DisplayChangeEventListener) }()); _ = displayChangeEventListener
        displayChangeEventListener.OnDisplayChangeEvent(func() *DisplayChangeEvent { value := any(eventObject); if value == nil { var zero *DisplayChangeEvent; return zero }; return value.(*DisplayChangeEvent) }())
}


var LastDisplayChangeEventHandler_classInit JavaClassInit
func LastDisplayChangeEventHandler_EnsureInitialized() {
LastDisplayChangeEventHandler_classInit.Ensure(func() {
LastDisplayChangeEventHandler_SINGLETON = NewLastDisplayChangeEventHandler()
})
}
func LastDisplayChangeEventHandler_SINGLETON_Access() **LastDisplayChangeEventHandler { LastDisplayChangeEventHandler_EnsureInitialized(); return &LastDisplayChangeEventHandler_SINGLETON }
