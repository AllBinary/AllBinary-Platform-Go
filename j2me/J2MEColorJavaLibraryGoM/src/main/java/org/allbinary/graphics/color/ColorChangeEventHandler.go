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

type ColorChangeEventHandler struct {
    BasicEventHandler
}

var ColorChangeEventHandler_EventHandler *ColorChangeEventHandler 


func NewColorChangeEventHandler() *ColorChangeEventHandler {
javaObject := new(ColorChangeEventHandler)
 return JavaInit_NewColorChangeEventHandler(javaObject, javaObject) }
func JavaInit_NewColorChangeEventHandler(this *ColorChangeEventHandler, javaSelf any) *ColorChangeEventHandler {
ColorChangeEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


// synchronized
func ColorChangeEventHandler_GetInstance() *ColorChangeEventHandler {
ColorChangeEventHandler_EnsureInitialized()

        return (*ColorChangeEventHandler_EventHandler_Access())
}


var ColorChangeEventHandler_classInit JavaClassInit
func ColorChangeEventHandler_EnsureInitialized() {
ColorChangeEventHandler_classInit.Ensure(func() {
ColorChangeEventHandler_EventHandler = NewColorChangeEventHandler()
})
}
func ColorChangeEventHandler_EventHandler_Access() **ColorChangeEventHandler { ColorChangeEventHandler_EnsureInitialized(); return &ColorChangeEventHandler_EventHandler }
