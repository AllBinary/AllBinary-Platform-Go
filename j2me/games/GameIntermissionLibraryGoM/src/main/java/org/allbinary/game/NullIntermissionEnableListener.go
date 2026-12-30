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

type NullIntermissionEnableListener struct {
}

// Implements IntermissionEnableListenerInterface

var NullIntermissionEnableListener_SINGLETON IntermissionEnableListenerInterface 


func NullIntermissionEnableListener_GetInstance() IntermissionEnableListenerInterface {
NullIntermissionEnableListener_EnsureInitialized()

        return (*NullIntermissionEnableListener_SINGLETON_Access())
}


func NewNullIntermissionEnableListener() *NullIntermissionEnableListener {
javaObject := new(NullIntermissionEnableListener)
 return JavaInit_NewNullIntermissionEnableListener(javaObject, javaObject) }
func JavaInit_NewNullIntermissionEnableListener(this *NullIntermissionEnableListener, javaSelf any) *NullIntermissionEnableListener {
NullIntermissionEnableListener_EnsureInitialized()

    
    return this
}


func (this *NullIntermissionEnableListener) NotifyIntermission(enable bool) {
}

var NullIntermissionEnableListener_classInit JavaClassInit
func NullIntermissionEnableListener_EnsureInitialized() {
NullIntermissionEnableListener_classInit.Ensure(func() {
NullIntermissionEnableListener_SINGLETON = NewNullIntermissionEnableListener()
})
}
func NullIntermissionEnableListener_SINGLETON_Access() *IntermissionEnableListenerInterface { NullIntermissionEnableListener_EnsureInitialized(); return &NullIntermissionEnableListener_SINGLETON }
