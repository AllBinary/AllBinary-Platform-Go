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

type AnimationEventHandler struct {
    BasicEventHandler
}

var AnimationEventHandler_EventHandler *AnimationEventHandler 


func NewAnimationEventHandler() *AnimationEventHandler {
javaObject := new(AnimationEventHandler)
 return JavaInit_NewAnimationEventHandler(javaObject, javaObject) }
func JavaInit_NewAnimationEventHandler(this *AnimationEventHandler, javaSelf any) *AnimationEventHandler {
AnimationEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


// synchronized
func AnimationEventHandler_GetInstance() *AnimationEventHandler {
AnimationEventHandler_EnsureInitialized()

        return (*AnimationEventHandler_EventHandler_Access())
}


var AnimationEventHandler_classInit JavaClassInit
func AnimationEventHandler_EnsureInitialized() {
AnimationEventHandler_classInit.Ensure(func() {
AnimationEventHandler_EventHandler = NewAnimationEventHandler()
})
}
func AnimationEventHandler_EventHandler_Access() **AnimationEventHandler { AnimationEventHandler_EnsureInitialized(); return &AnimationEventHandler_EventHandler }
