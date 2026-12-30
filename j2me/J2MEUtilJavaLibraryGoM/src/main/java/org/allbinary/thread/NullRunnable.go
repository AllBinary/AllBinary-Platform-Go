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

type NullRunnable struct {
    ARunnable
}

var NullRunnable_Instance *NullRunnable 


func NullRunnable_GetInstance() *NullRunnable {
NullRunnable_EnsureInitialized()

        return (*NullRunnable_Instance_Access())
}


func NewNullRunnable() *NullRunnable {
javaObject := new(NullRunnable)
 return JavaInit_NewNullRunnable(javaObject, javaObject) }
func JavaInit_NewNullRunnable(this *NullRunnable, javaSelf any) *NullRunnable {
NullRunnable_EnsureInitialized()

    
    JavaInit_NewARunnable(&this.ARunnable, javaSelf)
    return this
}


var NullRunnable_classInit JavaClassInit
func NullRunnable_EnsureInitialized() {
NullRunnable_classInit.Ensure(func() {
NullRunnable_Instance = NewNullRunnable()
})
}
func NullRunnable_Instance_Access() **NullRunnable { NullRunnable_EnsureInitialized(); return &NullRunnable_Instance }
