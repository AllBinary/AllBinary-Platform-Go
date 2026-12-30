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

type NullThread struct {
}

var NullThread_NULL_THREAD IThread 

func NewNullThread() *NullThread {
javaObject := new(NullThread)
 return JavaInit_NewNullThread(javaObject, javaObject) }
func JavaInit_NewNullThread(this *NullThread, javaSelf any) *NullThread {
NullThread_EnsureInitialized()

    
    return this
}


var NullThread_classInit JavaClassInit
func NullThread_EnsureInitialized() {
NullThread_classInit.Ensure(func() {
NullThread_NULL_THREAD = NewThread()
})
}
func NullThread_NULL_THREAD_Access() *IThread { NullThread_EnsureInitialized(); return &NullThread_NULL_THREAD }
