/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2026 AllBinary 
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

type ProgressEndListener struct {
}

var ProgressEndListener_Instance *ProgressEndListener 

func NewProgressEndListener() *ProgressEndListener {
javaObject := new(ProgressEndListener)
 return JavaInit_NewProgressEndListener(javaObject, javaObject) }
func JavaInit_NewProgressEndListener(this *ProgressEndListener, javaSelf any) *ProgressEndListener {
ProgressEndListener_EnsureInitialized()

    
    return this
}


func (this *ProgressEndListener) OnEndEvent() {
}


var ProgressEndListener_classInit JavaClassInit
func ProgressEndListener_EnsureInitialized() {
ProgressEndListener_classInit.Ensure(func() {
ProgressEndListener_Instance = NewProgressEndListener()
})
}
func ProgressEndListener_Instance_Access() **ProgressEndListener { ProgressEndListener_EnsureInitialized(); return &ProgressEndListener_Instance }
