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

type NullInputMappingEventListener struct {
}

// Implements InputMappingEventListenerInterface

var NullInputMappingEventListener_NULL_INPUT_MAPPING_EVENT_LISTENER *NullInputMappingEventListener 

func NewNullInputMappingEventListener() *NullInputMappingEventListener {
javaObject := new(NullInputMappingEventListener)
 return JavaInit_NewNullInputMappingEventListener(javaObject, javaObject) }
func JavaInit_NewNullInputMappingEventListener(this *NullInputMappingEventListener, javaSelf any) *NullInputMappingEventListener {
NullInputMappingEventListener_EnsureInitialized()

    
    return this
}


// throws Exception
func (this *NullInputMappingEventListener) OnInputMappingEvent(inputMappingEvent *InputMappingEvent) {
}


func (this *NullInputMappingEventListener) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

}


var NullInputMappingEventListener_classInit JavaClassInit
func NullInputMappingEventListener_EnsureInitialized() {
NullInputMappingEventListener_classInit.Ensure(func() {
NullInputMappingEventListener_NULL_INPUT_MAPPING_EVENT_LISTENER = NewNullInputMappingEventListener()
})
}
func NullInputMappingEventListener_NULL_INPUT_MAPPING_EVENT_LISTENER_Access() **NullInputMappingEventListener { NullInputMappingEventListener_EnsureInitialized(); return &NullInputMappingEventListener_NULL_INPUT_MAPPING_EVENT_LISTENER }
