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

type NullHealthListener struct {
}

// Implements HealthListenerInterface

var NullHealthListener_NULL_HEALTH_LISTENER *NullHealthListener 

func NewNullHealthListener() *NullHealthListener {
javaObject := new(NullHealthListener)
 return JavaInit_NewNullHealthListener(javaObject, javaObject) }
func JavaInit_NewNullHealthListener(this *NullHealthListener, javaSelf any) *NullHealthListener {
NullHealthListener_EnsureInitialized()

    
    return this
}


func (this *NullHealthListener) OnHealthChange() {
}

var NullHealthListener_classInit JavaClassInit
func NullHealthListener_EnsureInitialized() {
NullHealthListener_classInit.Ensure(func() {
NullHealthListener_NULL_HEALTH_LISTENER = NewNullHealthListener()
})
}
func NullHealthListener_NULL_HEALTH_LISTENER_Access() **NullHealthListener { NullHealthListener_EnsureInitialized(); return &NullHealthListener_NULL_HEALTH_LISTENER }
