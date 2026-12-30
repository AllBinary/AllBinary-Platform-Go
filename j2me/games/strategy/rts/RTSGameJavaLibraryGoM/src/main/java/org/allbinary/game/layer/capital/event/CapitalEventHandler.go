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

type CapitalEventHandler struct {
    BasicEventHandler
}



func NewCapitalEventHandler() *CapitalEventHandler {
javaObject := new(CapitalEventHandler)
 return JavaInit_NewCapitalEventHandler(javaObject, javaObject) }
func JavaInit_NewCapitalEventHandler(this *CapitalEventHandler, javaSelf any) *CapitalEventHandler {
    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


// throws Exception
func (this *CapitalEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var capitalEventListenerInterface CapitalEventListenerInterface = (func() CapitalEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero CapitalEventListenerInterface; return zero }; return value.(CapitalEventListenerInterface) }()); _ = capitalEventListenerInterface
        capitalEventListenerInterface.OnCapitalChangeEvent(func() *CapitalEvent { value := any(eventObject); if value == nil { var zero *CapitalEvent; return zero }; return value.(*CapitalEvent) }())
}
