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

type NullABRunnable struct {
    ABRunnable
}

var NullABRunnable_Instance *NullABRunnable 

func NewNullABRunnable() *NullABRunnable {
javaObject := new(NullABRunnable)
 return JavaInit_NewNullABRunnable(javaObject, javaObject) }
func JavaInit_NewNullABRunnable(this *NullABRunnable, javaSelf any) *NullABRunnable {
NullABRunnable_EnsureInitialized()

    
    JavaInit_NewABRunnable(&this.ABRunnable, javaSelf)
    return this
}


func NullABRunnable_GetInstance() *NullABRunnable {
NullABRunnable_EnsureInitialized()

        return (*NullABRunnable_Instance_Access())
}


// synchronized
func (this *NullABRunnable) IsRunning() bool {
        return false
}


var NullABRunnable_classInit JavaClassInit
func NullABRunnable_EnsureInitialized() {
NullABRunnable_classInit.Ensure(func() {
NullABRunnable_Instance = NewNullABRunnable()
})
}
func NullABRunnable_Instance_Access() **NullABRunnable { NullABRunnable_EnsureInitialized(); return &NullABRunnable_Instance }
