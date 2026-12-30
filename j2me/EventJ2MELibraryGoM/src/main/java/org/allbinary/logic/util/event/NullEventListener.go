/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type NullEventListener struct {
}

// Implements EventListenerInterface

var NullEventListener_NULL_EVENT_LISTENER *NullEventListener 

func NewNullEventListener() *NullEventListener {
javaObject := new(NullEventListener)
 return JavaInit_NewNullEventListener(javaObject, javaObject) }
func JavaInit_NewNullEventListener(this *NullEventListener, javaSelf any) *NullEventListener {
NullEventListener_EnsureInitialized()

    
    return this
}


func (this *NullEventListener) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

}


var NullEventListener_classInit JavaClassInit
func NullEventListener_EnsureInitialized() {
NullEventListener_classInit.Ensure(func() {
NullEventListener_NULL_EVENT_LISTENER = NewNullEventListener()
})
}
func NullEventListener_NULL_EVENT_LISTENER_Access() **NullEventListener { NullEventListener_EnsureInitialized(); return &NullEventListener_NULL_EVENT_LISTENER }
